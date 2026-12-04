package notascore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Versao é a versão deste SDK.
const Versao = "0.2.0"

// Endereços da API por ambiente.
const (
	URLHomologacao = "https://api-dev.notascore.com.br"
	URLProducao    = "https://api.notascore.com.br"
)

// Erro é a falha devolvida pela API (Problem Details com Codigo estável) ou pelo próprio SDK
// (Status 0: falha de rede, tempo esgotado).
type Erro struct {
	Status  int
	Codigo  string
	Titulo  string
	Detalhe string
	Campos  []CampoInvalido
	Corpo   map[string]any
}

// CampoInvalido aponta um campo recusado na validação.
type CampoInvalido struct {
	Campo    string `json:"campo"`
	Mensagem string `json:"mensagem"`
}

func (e *Erro) Error() string {
	if e.Detalhe != "" {
		return e.Titulo + ": " + e.Detalhe
	}
	return e.Titulo
}

// ErroDocumento é o motivo de rejeição de um documento.
type ErroDocumento struct {
	Codigo   string  `json:"codigo"`
	Mensagem *string `json:"mensagem"`
}

// Opcao ajusta uma chamada.
type Opcao func(*opcoesChamada)

type opcoesChamada struct{ idempotencyKey string }

// ComIdempotencyKey define a Idempotency-Key da emissão. Padrão: a refExterna do pedido.
func ComIdempotencyKey(chave string) Opcao {
	return func(o *opcoesChamada) { o.idempotencyKey = chave }
}

type especificacao struct {
	metodo        string
	caminho       string
	caminhoParams []string
	consulta      []string
	corpo         bool
	idempotencia  bool
	resposta      string
}

type nucleo struct {
	chave      string
	ambiente   string
	urlBase    string
	http       *http.Client
	tentativas int
}

func (n *nucleo) montar(spec especificacao, caminho []string, dados any) (string, []byte, map[string]any, error) {
	u := spec.caminho
	for i, p := range spec.caminhoParams {
		v := ""
		if i < len(caminho) {
			v = caminho[i]
		}
		u = strings.Replace(u, "{"+p+"}", url.PathEscape(v), 1)
	}
	resto := map[string]any{}
	if dados != nil {
		b, err := json.Marshal(dados)
		if err != nil {
			return "", nil, nil, err
		}
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		if err := d.Decode(&resto); err != nil {
			return "", nil, nil, err
		}
	}
	q := url.Values{}
	for _, c := range spec.consulta {
		if v, ok := resto[c]; ok && v != nil {
			q.Set(c, fmt.Sprint(v))
		}
		delete(resto, c)
	}
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var corpo []byte
	if spec.corpo {
		b, err := json.Marshal(resto)
		if err != nil {
			return "", nil, nil, err
		}
		corpo = b
	}
	return n.urlBase + u, corpo, resto, nil
}

func (n *nucleo) atraso(tentativa int) time.Duration {
	base := 500 * time.Millisecond * time.Duration(1<<tentativa)
	return time.Duration(float64(base) * (0.8 + rand.Float64()*0.4))
}

func esperar(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (n *nucleo) chamar(ctx context.Context, spec especificacao, caminho []string, dados any, opcoes []Opcao) ([]byte, error) {
	var op opcoesChamada
	for _, o := range opcoes {
		o(&op)
	}
	endereco, corpo, resto, err := n.montar(spec, caminho, dados)
	if err != nil {
		return nil, err
	}
	chaveIdem := ""
	if spec.idempotencia {
		chaveIdem = op.idempotencyKey
		if chaveIdem == "" {
			if r, ok := resto["refExterna"].(string); ok {
				chaveIdem = r
			}
		}
	}
	// Repetir é seguro em leitura, PUT/DELETE e emissão com chave; 429 nunca foi processado.
	seguro := spec.metodo != http.MethodPost || chaveIdem != ""
	for tentativa := 0; ; tentativa++ {
		var leitor io.Reader
		if corpo != nil {
			leitor = bytes.NewReader(corpo)
		}
		req, err := http.NewRequestWithContext(ctx, spec.metodo, endereco, leitor)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+n.chave)
		req.Header.Set("User-Agent", "notascore-go/"+Versao)
		if spec.resposta == "json" {
			req.Header.Set("Accept", "application/json")
		} else {
			req.Header.Set("Accept", "*/*")
		}
		if corpo != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if chaveIdem != "" {
			req.Header.Set("Idempotency-Key", chaveIdem)
		}
		resp, err := n.http.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if seguro && tentativa < n.tentativas {
				if e := esperar(ctx, n.atraso(tentativa)); e != nil {
					return nil, e
				}
				continue
			}
			return nil, &Erro{Codigo: "falha_de_rede", Titulo: "Não foi possível falar com a Notas Core", Detalhe: err.Error()}
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		repetivel := resp.StatusCode == 429 || (seguro && resp.StatusCode >= 500)
		if repetivel && tentativa < n.tentativas {
			espera := n.atraso(tentativa)
			if ra, e := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64); e == nil && ra > 0 {
				espera = time.Duration(min(ra, 30) * float64(time.Second))
			}
			if e := esperar(ctx, espera); e != nil {
				return nil, e
			}
			continue
		}
		if resp.StatusCode >= 400 {
			return nil, erroDaResposta(resp.StatusCode, b)
		}
		return b, nil
	}
}

func erroDaResposta(status int, b []byte) *Erro {
	var p struct {
		Codigo string          `json:"codigo"`
		Title  string          `json:"title"`
		Detail string          `json:"detail"`
		Campos []CampoInvalido `json:"campos"`
	}
	_ = json.Unmarshal(b, &p)
	var bruto map[string]any
	_ = json.Unmarshal(b, &bruto)
	e := &Erro{Status: status, Codigo: p.Codigo, Titulo: p.Title, Detalhe: p.Detail, Campos: p.Campos, Corpo: bruto}
	if e.Codigo == "" {
		e.Codigo = "erro_http"
	}
	if e.Titulo == "" {
		e.Titulo = "HTTP " + strconv.Itoa(status)
	}
	return e
}

func (n *nucleo) chamarJSON(ctx context.Context, spec especificacao, caminho []string, dados any, opcoes []Opcao, saida any) error {
	b, err := n.chamar(ctx, spec, caminho, dados, opcoes)
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, saida)
}

// paginar percorre a listagem por cursor, buscando a próxima página só quando precisa.
func paginar[T any](ctx context.Context, n *nucleo, spec especificacao, caminho []string, dados any, opcoes []Opcao) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		_, _, resto, err := n.montar(especificacao{}, nil, dados)
		if err != nil {
			yield(zero, err)
			return
		}
		cursor, _ := resto["cursor"].(string)
		for {
			pedido := map[string]any{}
			for k, v := range resto {
				pedido[k] = v
			}
			if cursor != "" {
				pedido["cursor"] = cursor
			}
			var pagina struct {
				Itens         []T     `json:"itens"`
				ProximoCursor *string `json:"proximoCursor"`
			}
			if err := n.chamarJSON(ctx, spec, caminho, pedido, opcoes, &pagina); err != nil {
				yield(zero, err)
				return
			}
			for _, item := range pagina.Itens {
				if !yield(item, nil) {
					return
				}
			}
			if pagina.ProximoCursor == nil || *pagina.ProximoCursor == "" {
				return
			}
			cursor = *pagina.ProximoCursor
		}
	}
}

// ErrSemChave é devolvido por Novo quando a chave está vazia.
var ErrSemChave = errors.New("notascore: informe a chave de API")
