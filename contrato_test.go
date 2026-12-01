package notascore

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"
)

// Contrato contra a HML (ADR 015), com a conta de teste sdk-testes. NOTASCORE_CHAVE_TESTE=ns_hml_…
func TestContrato(t *testing.T) {
	chave := os.Getenv("NOTASCORE_CHAVE_TESTE")
	if chave == "" {
		t.Skip("sem NOTASCORE_CHAVE_TESTE")
	}
	nc, err := Novo(chave)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ref := "sdk-go-" + strconv.FormatInt(time.Now().UnixMilli(), 10)
	e, err := nc.Empresas.Salvar(ctx, "sdk-teste", EmpresasSalvarDados{
		CNPJ: "70.344.288/0001-05", RazaoSocial: "SPEMM TECNOLOGIAS LTDA", MunicipioIBGE: "4106902",
		Regime: "SIMPLES_ME_EPP", AliquotaSimples: "15.50",
		Numeracao: &EmpresasSalvarDadosNumeracao{Serie: "9001", Proximo: "1"},
	})
	if err != nil || e.SerieDPS != "9001" {
		t.Fatal(e, err)
	}
	fortaleza := time.FixedZone("Fortaleza", -3*3600)
	pedido := DocumentosEmitirNfseDados{Empresa: "sdk-teste", RefExterna: ref, Competencia: time.Now().In(fortaleza).Format("2006-01-02"),
		CodigoServico: "040101", Descricao: "Teste de contrato do SDK de Go", ValorCentavos: "100"}
	d, err := nc.Documentos.EmitirNfse(ctx, pedido)
	if err != nil || d.Estado != "RECEBIDA" {
		t.Fatal(d, err)
	}
	d2, err := nc.Documentos.EmitirNfse(ctx, pedido)
	if err != nil || d2.ID != d.ID {
		t.Fatal("idempotência", d2, err)
	}
	c, err := nc.Documentos.Consultar(ctx, d.ID)
	if err != nil || c.RefExterna != ref {
		t.Fatal(c, err)
	}
	var ids []string
	for x, err := range nc.Documentos.Listar(ctx, DocumentosListarDados{RefExterna: ref}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, x.ID)
	}
	if len(ids) != 1 || ids[0] != d.ID {
		t.Fatal(ids)
	}
	ruim := pedido
	ruim.RefExterna, ruim.ValorCentavos = ref+"-x", "abc"
	_, err = nc.Documentos.EmitirNfse(ctx, ruim)
	var erro *Erro
	if !errors.As(err, &erro) || erro.Status != 422 || erro.Codigo != "validacao" {
		t.Fatal(err)
	}
}
