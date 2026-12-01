# Notas Core para Go

SDK oficial da [Notas Core](https://notascore.com.br) para Go: emita NFS-e pelo padrão nacional com poucas linhas.

```bash
go get github.com/notascore/sdk-go
```

```go
import notascore "github.com/notascore/sdk-go"

nc, err := notascore.Novo(os.Getenv("NOTASCORE_CHAVE")) // ns_hml_… (homologação) ou ns_prd_…

doc, err := nc.Documentos.EmitirNfse(ctx, notascore.DocumentosEmitirNfseDados{
	Empresa:       "minha-empresa",
	RefExterna:    "pedido-0001", // também vira a Idempotency-Key
	Competencia:   "2026-11-27",
	CodigoServico: "040101",
	Descricao:     "Consulta",
	ValorCentavos: "25000",
})

final, err := nc.Documentos.Aguardar(ctx, doc.ID, notascore.Espera{}) // AUTORIZADA ou REJEITADA
fmt.Println(final.Estado, final.NumeroNfse)
```

O que o SDK faz por você:

- escolhe o endereço certo pelo prefixo da chave (homologação ou produção);
- manda a `Idempotency-Key` igual à `RefExterna` na emissão;
- repete a chamada em 429 (respeitando o `Retry-After`), 5xx e falha de rede, só quando é seguro;
- devolve `*notascore.Erro` com `Codigo`, `Status`, `Titulo` e `Campos` (use `errors.As`);
- percorre a listagem por cursor com `for doc, err := range nc.Documentos.Listar(...)`;
- confere a assinatura dos webhooks com `notascore.VerificarAssinatura`.

Go 1.23 ou mais novo, sem dependências. Documentação completa: https://notascore.com.br/docs/sdks

Este repositório é gerado a partir da definição pública da API. Encontrou um problema? Escreva para suporte@notascore.com.br.
