package notascore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

type pedido struct {
	metodo, caminho, consulta string
	cab                       http.Header
	corpo                     map[string]any
}

type resposta struct {
	status int
	cab    map[string]string
	corpo  string
}

// servidor falso: devolve as respostas na ordem e guarda os pedidos.
func servidor(t *testing.T, respostas ...resposta) (*Cliente, *[]pedido) {
	t.Helper()
	var mu sync.Mutex
	var pedidos []pedido
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		b, _ := io.ReadAll(r.Body)
		var c map[string]any
		_ = json.Unmarshal(b, &c)
		pedidos = append(pedidos, pedido{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Clone(), c})
		if len(respostas) == 0 {
			t.Fatalf("pedido a mais: %s %s", r.Method, r.URL)
		}
		res := respostas[0]
		respostas = respostas[1:]
		for k, v := range res.cab {
			w.Header().Set(k, v)
		}
		w.WriteHeader(res.status)
		_, _ = io.WriteString(w, res.corpo)
	}))
	t.Cleanup(srv.Close)
	nc, err := Novo("ns_hml_abc", ComURLBase(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	return nc, &pedidos
}

const doc = `{"id":"d1","refExterna":"p1","estado":"RECEBIDA","numeroNfse":null,"erro":null}`

func TestAmbientePeloPrefixo(t *testing.T) {
	h, _ := Novo("ns_hml_x")
	p, _ := Novo("ns_prd_x")
	if h.Ambiente != "homologacao" || p.Ambiente != "producao" {
		t.Fatal(h.Ambiente, p.Ambiente)
	}
	if _, err := Novo(""); !errors.Is(err, ErrSemChave) {
		t.Fatal(err)
	}
}

func TestEmitirComChaveEIdempotencia(t *testing.T) {
	nc, ped := servidor(t, resposta{202, nil, doc})
	d, err := nc.Documentos.EmitirNfse(context.Background(), DocumentosEmitirNfseDados{
		Empresa: "e", RefExterna: "p1", Competencia: "2026-11-27", CodigoServico: "010501", Descricao: "x", ValorCentavos: "100",
	})
	if err != nil {
		t.Fatal(err)
	}
	p := (*ped)[0]
	if d.ID != "d1" || d.NumeroNfse != "" || p.caminho != "/v1/nfse" || p.metodo != "POST" {
		t.Fatalf("%+v %+v", d, p)
	}
	if p.cab.Get("Authorization") != "Bearer ns_hml_abc" || p.cab.Get("Idempotency-Key") != "p1" {
		t.Fatal(p.cab)
	}
	if p.corpo["valorCentavos"] != "100" {
		t.Fatal(p.corpo)
	}
	if _, tem := p.corpo["tomador"]; tem {
		t.Fatal("campo opcional vazio foi enviado")
	}
}

func TestCaminhoCodificadoEConsulta(t *testing.T) {
	nc, ped := servidor(t, resposta{200, nil, `{"serie":"1"}`}, resposta{200, nil, `{"itens":[],"proximoCursor":null}`})
	ctx := context.Background()
	if _, err := nc.Empresas.ConsultarNumeracao(ctx, "minha empresa"); err != nil {
		t.Fatal(err)
	}
	limite := 5
	for _, err := range nc.Documentos.Listar(ctx, DocumentosListarDados{RefExterna: "p 1", Limite: &limite}) {
		if err != nil {
			t.Fatal(err)
		}
	}
	if (*ped)[0].caminho != "/v1/empresas/minha%20empresa/numeracao" {
		t.Fatal((*ped)[0].caminho)
	}
	if (*ped)[1].consulta != "limite=5&refExterna=p+1" {
		t.Fatal((*ped)[1].consulta)
	}
}

func TestRepeticoesSoQuandoSeguro(t *testing.T) {
	nc, ped := servidor(t, resposta{503, nil, `{}`}, resposta{200, nil, doc})
	if _, err := nc.Documentos.Consultar(context.Background(), "d1"); err != nil {
		t.Fatal(err)
	}
	if len(*ped) != 2 {
		t.Fatal(len(*ped))
	}
	nc2, ped2 := servidor(t, resposta{503, nil, `{"codigo":"erro_interno","title":"Erro interno"}`})
	_, err := nc2.Documentos.Cancelar(context.Background(), "d1", DocumentosCancelarDados{Motivo: "1", Justificativa: "xxxxxxxxxxxxxxxxxxxx"})
	var e *Erro
	if !errors.As(err, &e) || e.Status != 503 || len(*ped2) != 1 {
		t.Fatal(err, len(*ped2))
	}
}

func TestRetryAfterNo429(t *testing.T) {
	nc, ped := servidor(t, resposta{429, map[string]string{"Retry-After": "1"}, `{"codigo":"limite_de_requisicoes"}`}, resposta{200, nil, doc})
	t0 := time.Now()
	if _, err := nc.Documentos.Cancelar(context.Background(), "d1", DocumentosCancelarDados{Motivo: "1", Justificativa: "xxxxxxxxxxxxxxxxxxxx"}); err != nil {
		t.Fatal(err)
	}
	if len(*ped) != 2 || time.Since(t0) < 950*time.Millisecond {
		t.Fatal(len(*ped), time.Since(t0))
	}
}

func TestErroTipado(t *testing.T) {
	nc, _ := servidor(t, resposta{422, nil, `{"title":"Dados inválidos","codigo":"validacao","campos":[{"campo":"valorCentavos","mensagem":"só dígitos"}]}`})
	_, err := nc.Empresas.Consultar(context.Background(), "x")
	var e *Erro
	if !errors.As(err, &e) || e.Codigo != "validacao" || e.Campos[0].Campo != "valorCentavos" {
		t.Fatal(err)
	}
}

func TestPaginacaoXMLEAguardar(t *testing.T) {
	nc, ped := servidor(t,
		resposta{200, nil, `{"itens":[{"id":"a"},{"id":"b"}],"proximoCursor":"b"}`},
		resposta{200, nil, `{"itens":[{"id":"c"}],"proximoCursor":null}`},
		resposta{200, map[string]string{"Content-Type": "application/xml"}, `<NFSe/>`},
		resposta{200, nil, doc},
		resposta{200, nil, `{"id":"d1","estado":"AUTORIZADA","numeroNfse":"12","erro":null}`},
	)
	ctx := context.Background()
	var ids []string
	for d, err := range nc.Documentos.Listar(ctx, DocumentosListarDados{}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, d.ID)
	}
	if len(ids) != 3 || ids[2] != "c" || (*ped)[1].consulta != "cursor=b" {
		t.Fatal(ids, (*ped)[1].consulta)
	}
	if x, err := nc.Documentos.BaixarXML(ctx, "d1"); err != nil || x != "<NFSe/>" {
		t.Fatal(x, err)
	}
	d, err := nc.Documentos.Aguardar(ctx, "d1", Espera{Intervalo: 10 * time.Millisecond})
	if err != nil || d.Estado != "AUTORIZADA" || d.NumeroNfse != "12" {
		t.Fatal(d, err)
	}
}

func TestDANFSeEmBytes(t *testing.T) {
	nc, ped := servidor(t, resposta{200, map[string]string{"Content-Type": "application/pdf"}, "%PDF-1"})
	b, err := nc.Documentos.BaixarPDF(context.Background(), "d1")
	if err != nil || string(b) != "%PDF-1" || (*ped)[0].caminho != "/v1/documentos/d1/pdf" {
		t.Fatal(string(b), err, (*ped)[0].caminho)
	}
}

func TestAssinaturaDoWebhook(t *testing.T) {
	segredo, corpo := "whsec_teste", []byte(`{"id":"e1"}`)
	agora := time.Unix(1_800_000_000, 0)
	ts := strconv.FormatInt(agora.Unix(), 10)
	m := hmac.New(sha256.New, []byte(segredo))
	m.Write([]byte(ts + "."))
	m.Write(corpo)
	cab := "t=" + ts + ",v1=" + hex.EncodeToString(m.Sum(nil))
	tol := 5 * time.Minute
	if !VerificarAssinaturaEm(segredo, corpo, cab, agora, tol) {
		t.Fatal("assinatura certa recusada")
	}
	if VerificarAssinaturaEm(segredo, append(corpo, ' '), cab, agora, tol) ||
		VerificarAssinaturaEm("outro", corpo, cab, agora, tol) ||
		VerificarAssinaturaEm(segredo, corpo, cab, agora.Add(301*time.Second), tol) ||
		VerificarAssinaturaEm(segredo, corpo, "", agora, tol) {
		t.Fatal("assinatura errada aceita")
	}
}
