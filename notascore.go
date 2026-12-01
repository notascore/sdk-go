// Package notascore é o SDK oficial da Notas Core: API de NFS-e pelo padrão nacional.
//
//	nc, err := notascore.Novo(os.Getenv("NOTASCORE_CHAVE")) // ns_hml_… ou ns_prd_…
//	doc, err := nc.Documentos.EmitirNfse(ctx, notascore.DocumentosEmitirNfseDados{
//		Empresa:       "minha-empresa",
//		RefExterna:    "pedido-0001", // também vira a Idempotency-Key
//		Competencia:   "2026-11-27",
//		CodigoServico: "040101",
//		Descricao:     "Consulta",
//		ValorCentavos: "25000",
//	})
//	final, err := nc.Documentos.Aguardar(ctx, doc.ID, notascore.Espera{}) // AUTORIZADA ou REJEITADA
//
// Documentação: https://notascore.com.br/docs/sdks
package notascore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Cliente da API da Notas Core.
type Cliente struct {
	// Ambiente é "homologacao" ou "producao".
	Ambiente    string
	Documentos  *Documentos
	Empresas    *Empresas
	Certificado *Certificado
	Exportacoes *Exportacoes
	Webhooks    *Webhooks
}

// Config ajusta o cliente em Novo.
type Config func(*nucleo)

// ComAmbiente força o ambiente ("homologacao" ou "producao"). Padrão: o prefixo da chave.
func ComAmbiente(ambiente string) Config {
	return func(n *nucleo) {
		n.ambiente = ambiente
		n.urlBase = ""
	}
}

// ComURLBase troca o endereço da API (testes ou proxy).
func ComURLBase(u string) Config { return func(n *nucleo) { n.urlBase = strings.TrimRight(u, "/") } }

// ComHTTPClient usa um http.Client próprio (o tempo limite dele vale para cada tentativa).
func ComHTTPClient(c *http.Client) Config { return func(n *nucleo) { n.http = c } }

// ComTentativas define quantas novas tentativas além da primeira. Padrão: 2.
func ComTentativas(t int) Config { return func(n *nucleo) { n.tentativas = t } }

// Novo cria o cliente. O ambiente sai do prefixo da chave: ns_prd_ é produção, o resto homologação.
func Novo(chave string, configs ...Config) (*Cliente, error) {
	if chave == "" {
		return nil, ErrSemChave
	}
	n := &nucleo{chave: chave, tentativas: 2, http: &http.Client{Timeout: 30 * time.Second}}
	if strings.HasPrefix(chave, "ns_prd_") {
		n.ambiente = "producao"
	} else {
		n.ambiente = "homologacao"
	}
	for _, c := range configs {
		c(n)
	}
	if n.urlBase == "" {
		n.urlBase = URLHomologacao
		if n.ambiente == "producao" {
			n.urlBase = URLProducao
		}
	}
	return &Cliente{
		Ambiente:    n.ambiente,
		Documentos:  &Documentos{n},
		Empresas:    &Empresas{n},
		Certificado: &Certificado{n},
		Exportacoes: &Exportacoes{n},
		Webhooks:    &Webhooks{n},
	}, nil
}

// Espera ajusta Aguardar. Zeros usam os padrões (2 s e 2 min).
type Espera struct {
	Intervalo   time.Duration
	TempoLimite time.Duration
}

var estadosFinais = map[string]bool{"AUTORIZADA": true, "REJEITADA": true, "CANCELADA": true}

// Aguardar espera o documento chegar a AUTORIZADA, REJEITADA ou CANCELADA. Prefira o webhook em produção.
func (r *Documentos) Aguardar(ctx context.Context, id string, e Espera) (*DocumentosConsultarResposta, error) {
	if e.Intervalo == 0 {
		e.Intervalo = 2 * time.Second
	}
	if e.TempoLimite == 0 {
		e.TempoLimite = 2 * time.Minute
	}
	fim := time.Now().Add(e.TempoLimite)
	for {
		d, err := r.Consultar(ctx, id)
		if err != nil {
			return nil, err
		}
		if estadosFinais[d.Estado] {
			return d, nil
		}
		if time.Now().After(fim) {
			return d, &Erro{Codigo: "tempo_esgotado", Titulo: "O documento não chegou a um estado final no prazo", Detalhe: "Estado atual: " + d.Estado + "."}
		}
		if err := esperar(ctx, e.Intervalo); err != nil {
			return nil, err
		}
	}
}

// VerificarAssinatura confere o cabeçalho NotasCore-Assinatura (t=<unix>,v1=<hex>) de um webhook:
// HMAC-SHA256 do segredo sobre "t.corpoBruto", com tolerância de 5 minutos. Use o corpo BRUTO.
func VerificarAssinatura(segredo string, corpoBruto []byte, cabecalho string) bool {
	return VerificarAssinaturaEm(segredo, corpoBruto, cabecalho, time.Now(), 5*time.Minute)
}

// VerificarAssinaturaEm é VerificarAssinatura com relógio e tolerância explícitos.
func VerificarAssinaturaEm(segredo string, corpoBruto []byte, cabecalho string, agora time.Time, tolerancia time.Duration) bool {
	var t, v1 string
	for _, parte := range strings.Split(cabecalho, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(parte), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			t = v
		case "v1":
			v1 = v
		}
	}
	ts, err := strconv.ParseInt(t, 10, 64)
	if err != nil || v1 == "" {
		return false
	}
	if math.Abs(float64(agora.Unix()-ts)) > tolerancia.Seconds() {
		return false
	}
	m := hmac.New(sha256.New, []byte(segredo))
	m.Write([]byte(t + "."))
	m.Write(corpoBruto)
	esperado := hex.EncodeToString(m.Sum(nil))
	return hmac.Equal([]byte(esperado), []byte(v1))
}
