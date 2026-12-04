// Código gerado a partir do OpenAPI da Notas Core (2026-11-28). Não edite à mão.

package notascore

import (
	"context"
	"iter"
)

var _ = context.Background

// Documentos agrupa as operações de documentos.
type Documentos struct{ n *nucleo }

// Empresas agrupa as operações de empresas.
type Empresas struct{ n *nucleo }

// Certificado agrupa as operações de certificado.
type Certificado struct{ n *nucleo }

// Exportacoes agrupa as operações de exportacoes.
type Exportacoes struct{ n *nucleo }

// Webhooks agrupa as operações de webhooks.
type Webhooks struct{ n *nucleo }

type DocumentosEmitirNfseDadosTomadorEndereco struct {
	// Código IBGE do município, 7 dígitos.
	MunicipioIBGE string `json:"municipioIbge"`
	// CEP, com ou sem traço.
	Cep string `json:"cep"`
	// Rua, avenida etc.
	Logradouro string `json:"logradouro"`
	// Número (ou S/N).
	Numero string `json:"numero"`
	// Complemento.
	Complemento string `json:"complemento,omitempty"`
	// Bairro.
	Bairro string `json:"bairro"`
}

type DocumentosEmitirNfseDadosTomador struct {
	// CPF ou CNPJ, com ou sem pontuação.
	Documento string `json:"documento"`
	// Nome ou razão social.
	Nome string `json:"nome"`
	// E-mail do tomador (vai na nota).
	Email string `json:"email,omitempty"`
	// Endereço nacional. Obrigatório quando o IBS/CBS do serviço incide no endereço do tomador (erro tomador_sem_endereco).
	Endereco *DocumentosEmitirNfseDadosTomadorEndereco `json:"endereco,omitempty"`
}

type DocumentosEmitirNfseDadosIbsCbs struct {
	// NBS com 9 dígitos (aceita 1.1506.21.00).
	NBS string `json:"nbs,omitempty"`
	// Classificação tributária (cClassTrib), 6 dígitos; o CST sai dos 3 primeiros.
	Classificacao string `json:"classificacao,omitempty"`
	// Indicador da operação (cIndOp), 6 dígitos.
	IndicadorOperacao string `json:"indicadorOperacao,omitempty"`
	// 1 para consumo pessoal, 0 para não. Padrão: 1 para CPF ou sem tomador, 0 para CNPJ.
	ConsumoFinal string `json:"consumoFinal,omitempty"`
}

type DocumentosEmitirNfseDados struct {
	// refExterna da empresa emitente, cadastrada antes em PUT /v1/empresas/{refExterna}.
	Empresa string `json:"empresa"`
	// Seu identificador da venda ou atendimento. Único para sempre na conta e no ambiente.
	RefExterna string `json:"refExterna"`
	// Data de competência do serviço (AAAA-MM-DD); não pode ser posterior à emissão.
	Competencia string `json:"competencia"`
	// Código de tributação nacional com 6 dígitos (item, subitem e desdobro), ex.: 010501.
	CodigoServico string `json:"codigoServico"`
	// Descrição do serviço na nota (até 2.000 caracteres).
	Descricao string `json:"descricao"`
	// Valor do serviço em centavos, só dígitos: "9990" é R$ 99,90.
	ValorCentavos string `json:"valorCentavos"`
	// Quem contratou o serviço. Sem tomador, a nota sai sem identificação do tomador.
	Tomador *DocumentosEmitirNfseDadosTomador `json:"tomador,omitempty"`
	// Reforma tributária (opcional): substitui o que a Notas Core preenche pela tabela oficial (Anexo VIII).
	IbsCbs *DocumentosEmitirNfseDadosIbsCbs `json:"ibsCbs,omitempty"`
}

type DocumentosEmitirNfseResposta struct {
	ID           string         `json:"id"`
	RefExterna   string         `json:"refExterna"`
	Tipo         string         `json:"tipo"`
	Ambiente     string         `json:"ambiente"`
	Estado       string         `json:"estado"`
	Serie        string         `json:"serie"`
	Numero       string         `json:"numero"`
	IDDPS        string         `json:"idDps"`
	ChaveAcesso  string         `json:"chaveAcesso"`
	NumeroNfse   string         `json:"numeroNfse"`
	Erro         *ErroDocumento `json:"erro"`
	CriadoEm     string         `json:"criadoEm"`
	AtualizadoEm string         `json:"atualizadoEm"`
	Avisos       []string       `json:"avisos"`
}

type DocumentosConsultarResposta struct {
	ID           string         `json:"id"`
	RefExterna   string         `json:"refExterna"`
	Tipo         string         `json:"tipo"`
	Ambiente     string         `json:"ambiente"`
	Estado       string         `json:"estado"`
	Serie        string         `json:"serie"`
	Numero       string         `json:"numero"`
	IDDPS        string         `json:"idDps"`
	ChaveAcesso  string         `json:"chaveAcesso"`
	NumeroNfse   string         `json:"numeroNfse"`
	Erro         *ErroDocumento `json:"erro"`
	CriadoEm     string         `json:"criadoEm"`
	AtualizadoEm string         `json:"atualizadoEm"`
}

type DocumentosListarDados struct {
	// Filtra pela sua referência.
	RefExterna string `json:"refExterna,omitempty"`
	// Itens por página, de 1 a 200 (padrão 50).
	Limite *int `json:"limite,omitempty"`
	// O proximoCursor da página anterior.
	Cursor string `json:"cursor,omitempty"`
}

type DocumentosListarItem struct {
	ID           string         `json:"id"`
	RefExterna   string         `json:"refExterna"`
	Tipo         string         `json:"tipo"`
	Ambiente     string         `json:"ambiente"`
	Estado       string         `json:"estado"`
	Serie        string         `json:"serie"`
	Numero       string         `json:"numero"`
	IDDPS        string         `json:"idDps"`
	ChaveAcesso  string         `json:"chaveAcesso"`
	NumeroNfse   string         `json:"numeroNfse"`
	Erro         *ErroDocumento `json:"erro"`
	CriadoEm     string         `json:"criadoEm"`
	AtualizadoEm string         `json:"atualizadoEm"`
}

type DocumentosCancelarDados struct {
	// 1 erro na emissão, 2 serviço não prestado, 9 outros.
	Motivo string `json:"motivo"`
	// Justificativa do cancelamento, de 15 a 255 caracteres.
	Justificativa string `json:"justificativa"`
}

type DocumentosCancelarResposta struct {
	ID           string         `json:"id"`
	RefExterna   string         `json:"refExterna"`
	Tipo         string         `json:"tipo"`
	Ambiente     string         `json:"ambiente"`
	Estado       string         `json:"estado"`
	Serie        string         `json:"serie"`
	Numero       string         `json:"numero"`
	IDDPS        string         `json:"idDps"`
	ChaveAcesso  string         `json:"chaveAcesso"`
	NumeroNfse   string         `json:"numeroNfse"`
	Erro         *ErroDocumento `json:"erro"`
	CriadoEm     string         `json:"criadoEm"`
	AtualizadoEm string         `json:"atualizadoEm"`
}

type EmpresasSalvarDadosNumeracao struct {
	// Série da DPS, de 1 a 99999.
	Serie string `json:"serie"`
	// Próximo número a usar (se outro sistema já emitiu nesta série, o seguinte ao último).
	Proximo string `json:"proximo"`
}

type EmpresasSalvarDados struct {
	// CNPJ da empresa emitente, com ou sem pontuação. Não muda depois do cadastro.
	CNPJ string `json:"cnpj"`
	// Razão social.
	RazaoSocial string `json:"razaoSocial"`
	// Código IBGE do município da empresa, 7 dígitos.
	MunicipioIBGE string `json:"municipioIbge"`
	// SIMPLES_ME_EPP, MEI ou NORMAL.
	Regime string `json:"regime"`
	// Regime especial de tributação da NFS-e (0 nenhum, padrão).
	RegimeEspecial string `json:"regimeEspecial,omitempty"`
	// Inscrição municipal, se o município exigir.
	InscricaoMunicipal string `json:"inscricaoMunicipal,omitempty"`
	// ME/EPP do Simples: alíquota aproximada dos tributos, no formato 6.00.
	AliquotaSimples string `json:"aliquotaSimples,omitempty"`
	// Reforma tributária: atividade do Simples (padrão pela tabela oficial).
	AtividadeSimples string `json:"atividadeSimples,omitempty"`
	// Reforma tributária: regime de apuração do IBS/CBS no Simples (1, 2 ou 3).
	RegimeIbsCbs string `json:"regimeIbsCbs,omitempty"`
	// NBS usada quando o serviço tem várias NBS possíveis (9 dígitos; aceita 1.1506.21.00).
	NBSPadrao string `json:"nbsPadrao,omitempty"`
	// Obrigatória no cadastro: série e próximo número da DPS. Use uma série só da Notas Core.
	Numeracao *EmpresasSalvarDadosNumeracao `json:"numeracao,omitempty"`
}

type EmpresasSalvarResposta struct {
	ID                 string `json:"id"`
	RefExterna         string `json:"refExterna"`
	CNPJ               string `json:"cnpj"`
	RazaoSocial        string `json:"razaoSocial"`
	MunicipioIBGE      string `json:"municipioIbge"`
	Regime             string `json:"regime"`
	RegimeEspecial     string `json:"regimeEspecial"`
	InscricaoMunicipal string `json:"inscricaoMunicipal"`
	AliquotaSimples    string `json:"aliquotaSimples"`
	AtividadeSimples   string `json:"atividadeSimples"`
	RegimeIbsCbs       string `json:"regimeIbsCbs"`
	NBSPadrao          string `json:"nbsPadrao"`
	Ambiente           string `json:"ambiente"`
	SerieDPS           string `json:"serieDps"`
	CriadaEm           string `json:"criadaEm"`
}

type EmpresasConsultarResposta struct {
	ID                 string `json:"id"`
	RefExterna         string `json:"refExterna"`
	CNPJ               string `json:"cnpj"`
	RazaoSocial        string `json:"razaoSocial"`
	MunicipioIBGE      string `json:"municipioIbge"`
	Regime             string `json:"regime"`
	RegimeEspecial     string `json:"regimeEspecial"`
	InscricaoMunicipal string `json:"inscricaoMunicipal"`
	AliquotaSimples    string `json:"aliquotaSimples"`
	AtividadeSimples   string `json:"atividadeSimples"`
	RegimeIbsCbs       string `json:"regimeIbsCbs"`
	NBSPadrao          string `json:"nbsPadrao"`
	Ambiente           string `json:"ambiente"`
	SerieDPS           string `json:"serieDps"`
	CriadaEm           string `json:"criadaEm"`
}

type EmpresasConsultarNumeracaoResposta struct {
	Serie    string `json:"serie"`
	Proximo  string `json:"proximo"`
	Sugestao string `json:"sugestao"`
	Consulta string `json:"consulta"`
}

type EmpresasAjustarNumeracaoDados struct {
	// Novo próximo número, maior ou igual ao atual.
	Proximo string `json:"proximo"`
}

type EmpresasAjustarNumeracaoResposta struct {
	Serie   string `json:"serie"`
	Proximo string `json:"proximo"`
}

type CertificadoCriarLinkResposta struct {
	URL      string `json:"url"`
	ExpiraEm string `json:"expiraEm"`
}

type CertificadoConsultarRespostaCredencial struct {
	Tipo      string `json:"tipo"`
	Titular   string `json:"titular"`
	ValidoAte string `json:"validoAte"`
	CriadaEm  string `json:"criadaEm"`
}

type CertificadoConsultarResposta struct {
	Pronta         bool                                    `json:"pronta"`
	Credencial     *CertificadoConsultarRespostaCredencial `json:"credencial"`
	DiasParaVencer int                                     `json:"diasParaVencer"`
}

type ExportacoesResumoRespostaAutorizadas struct {
	Quantidade    int    `json:"quantidade"`
	ValorCentavos string `json:"valorCentavos"`
}

type ExportacoesResumoRespostaCanceladas struct {
	Quantidade    int    `json:"quantidade"`
	ValorCentavos string `json:"valorCentavos"`
}

type ExportacoesResumoRespostaSubstituidas struct {
	Quantidade int `json:"quantidade"`
}

type ExportacoesResumoResposta struct {
	Competencia  string                                 `json:"competencia"`
	Autorizadas  *ExportacoesResumoRespostaAutorizadas  `json:"autorizadas"`
	Canceladas   *ExportacoesResumoRespostaCanceladas   `json:"canceladas"`
	Substituidas *ExportacoesResumoRespostaSubstituidas `json:"substituidas"`
	Eventos      int                                    `json:"eventos"`
}

type ExportacoesCriarDados struct {
	// Mês no formato AAAA-MM.
	Competencia string `json:"competencia"`
	// PAINEL (download pelo seu painel, padrão) ou CONTADOR (link enviado ao contador).
	Finalidade string `json:"finalidade,omitempty"`
	// Validade do link em horas, de 1 a 240 (padrão 24).
	ValidadeHoras *int `json:"validadeHoras,omitempty"`
}

type ExportacoesCriarRespostaResumoAutorizadas struct {
	Quantidade    int    `json:"quantidade"`
	ValorCentavos string `json:"valorCentavos"`
}

type ExportacoesCriarRespostaResumoCanceladas struct {
	Quantidade    int    `json:"quantidade"`
	ValorCentavos string `json:"valorCentavos"`
}

type ExportacoesCriarRespostaResumoSubstituidas struct {
	Quantidade int `json:"quantidade"`
}

type ExportacoesCriarRespostaResumo struct {
	Competencia  string                                      `json:"competencia"`
	Autorizadas  *ExportacoesCriarRespostaResumoAutorizadas  `json:"autorizadas"`
	Canceladas   *ExportacoesCriarRespostaResumoCanceladas   `json:"canceladas"`
	Substituidas *ExportacoesCriarRespostaResumoSubstituidas `json:"substituidas"`
	Eventos      int                                         `json:"eventos"`
}

type ExportacoesCriarResposta struct {
	Token    string                          `json:"token"`
	URL      string                          `json:"url"`
	ExpiraEm string                          `json:"expiraEm"`
	Resumo   *ExportacoesCriarRespostaResumo `json:"resumo"`
}

type ExportacoesRevogarDados struct {
	// Quais links revogar: CONTADOR (padrão) ou PAINEL.
	Finalidade string `json:"finalidade,omitempty"`
}

type ExportacoesRevogarResposta struct {
	Revogados int `json:"revogados"`
}

type WebhooksCriarDados struct {
	// Endereço https público, na porta 443.
	URL string `json:"url"`
	// Eventos assinados. Vazio recebe todos.
	Eventos []string `json:"eventos,omitempty"`
}

type WebhooksCriarResposta struct {
	ID       string   `json:"id"`
	URL      string   `json:"url"`
	Eventos  []string `json:"eventos"`
	Ativo    bool     `json:"ativo"`
	CriadoEm string   `json:"criadoEm"`
	Segredo  string   `json:"segredo"`
}

type WebhooksListarRespostaItensItem struct {
	ID       string   `json:"id"`
	URL      string   `json:"url"`
	Eventos  []string `json:"eventos"`
	Ativo    bool     `json:"ativo"`
	CriadoEm string   `json:"criadoEm"`
}

type WebhooksListarResposta struct {
	Itens []WebhooksListarRespostaItensItem `json:"itens"`
}

type WebhooksRotacionarSegredoResposta struct {
	ID      string `json:"id"`
	Segredo string `json:"segredo"`
}

type WebhooksTestarResposta struct {
	EventoID string `json:"eventoId"`
}

type WebhooksListarEntregasRespostaItensItem struct {
	ID           string `json:"id"`
	EventoID     string `json:"eventoId"`
	Tipo         string `json:"tipo"`
	Estado       string `json:"estado"`
	Tentativas   int    `json:"tentativas"`
	UltimoStatus int    `json:"ultimoStatus"`
	UltimoErro   string `json:"ultimoErro"`
	LatenciaMs   int    `json:"latenciaMs"`
	ExecutarEm   string `json:"executarEm"`
	EntregueEm   string `json:"entregueEm"`
	CriadaEm     string `json:"criadaEm"`
}

type WebhooksListarEntregasResposta struct {
	Itens []WebhooksListarEntregasRespostaItensItem `json:"itens"`
}

type WebhooksReenviarEntregaResposta struct {
	Reenviada bool `json:"reenviada"`
}

// EmitirNfse: Emitir NFS-e. Pede a emissão de uma NFS-e pelo padrão nacional. Responde 202 na hora; a emissão segue em segundo plano e o resultado chega pelo webhook ou pela consulta do documento. Na vigência da reforma tributária, a Notas Core preenche NBS e o grupo IBS/CBS pela tabela oficial; a resposta traz `avisos` quando precisou escolher entre opções.
//
// POST /v1/nfse
func (r *Documentos) EmitirNfse(ctx context.Context, dados DocumentosEmitirNfseDados, opcoes ...Opcao) (*DocumentosEmitirNfseResposta, error) {
	var saida DocumentosEmitirNfseResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/nfse", caminhoParams: []string{}, consulta: []string{}, corpo: true, idempotencia: true, resposta: "json"}, []string{}, dados, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Consultar: Consultar documento. Estado atual da nota: RECEBIDA, ASSINADA, ENVIADA, AUTORIZADA, REJEITADA, INCERTA (a Notas Core está conferindo na SEFIN), FALHA_TECNICA, CANCELAMENTO_PEDIDO ou CANCELADA. Na rejeição, `erro` traz o código oficial da SEFIN.
//
// GET /v1/documentos/{id}
func (r *Documentos) Consultar(ctx context.Context, id string, opcoes ...Opcao) (*DocumentosConsultarResposta, error) {
	var saida DocumentosConsultarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "GET", caminho: "/v1/documentos/{id}", caminhoParams: []string{"id"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{id}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Listar: Listar documentos. Do mais novo para o mais antigo, paginado por cursor.
//
// GET /v1/documentos
func (r *Documentos) Listar(ctx context.Context, dados DocumentosListarDados, opcoes ...Opcao) iter.Seq2[DocumentosListarItem, error] {
	return paginar[DocumentosListarItem](ctx, r.n, especificacao{metodo: "GET", caminho: "/v1/documentos", caminhoParams: []string{}, consulta: []string{"refExterna", "limite", "cursor"}, corpo: false, idempotencia: false, resposta: "json"}, []string{}, dados, opcoes)
}

// BaixarXML: Baixar o XML da NFS-e. O XML oficial da NFS-e autorizada, exatamente como a SEFIN devolveu.
//
// GET /v1/documentos/{id}/xml
func (r *Documentos) BaixarXML(ctx context.Context, id string, opcoes ...Opcao) (string, error) {
	b, err := r.n.chamar(ctx, especificacao{metodo: "GET", caminho: "/v1/documentos/{id}/xml", caminhoParams: []string{"id"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "texto"}, []string{id}, nil, opcoes)
	return string(b), err
}

// BaixarPDF: Baixar o DANFSe (PDF). O DANFSe v2.0 da NFS-e autorizada, gerado do XML oficial no leiaute da NT SE/CGNFS-e nº 008. Nota cancelada sai com a marca "CANCELADA".
//
// GET /v1/documentos/{id}/pdf
func (r *Documentos) BaixarPDF(ctx context.Context, id string, opcoes ...Opcao) ([]byte, error) {
	b, err := r.n.chamar(ctx, especificacao{metodo: "GET", caminho: "/v1/documentos/{id}/pdf", caminhoParams: []string{"id"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "binario"}, []string{id}, nil, opcoes)
	return b, err
}

// Cancelar: Cancelar NFS-e. Pede o cancelamento à SEFIN. A nota fica em CANCELAMENTO_PEDIDO até o evento ser registrado; o resultado chega por document.canceled ou document.cancel_rejected.
//
// POST /v1/documentos/{id}/cancelar
func (r *Documentos) Cancelar(ctx context.Context, id string, dados DocumentosCancelarDados, opcoes ...Opcao) (*DocumentosCancelarResposta, error) {
	var saida DocumentosCancelarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/documentos/{id}/cancelar", caminhoParams: []string{"id"}, consulta: []string{}, corpo: true, idempotencia: false, resposta: "json"}, []string{id}, dados, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Salvar: Cadastrar ou atualizar empresa. Uma conta pode ter muitas empresas (CNPJs), cada uma pela sua refExterna. No cadastro, informe a série e o próximo número da DPS; a série não muda depois. Os campos da reforma tributária são opcionais: vazios, vale a tabela oficial.
//
// PUT /v1/empresas/{refExterna}
func (r *Empresas) Salvar(ctx context.Context, refExterna string, dados EmpresasSalvarDados, opcoes ...Opcao) (*EmpresasSalvarResposta, error) {
	var saida EmpresasSalvarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "PUT", caminho: "/v1/empresas/{refExterna}", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: true, idempotencia: false, resposta: "json"}, []string{refExterna}, dados, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Consultar: Consultar empresa. Os dados cadastrados da empresa.
//
// GET /v1/empresas/{refExterna}
func (r *Empresas) Consultar(ctx context.Context, refExterna string, opcoes ...Opcao) (*EmpresasConsultarResposta, error) {
	var saida EmpresasConsultarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "GET", caminho: "/v1/empresas/{refExterna}", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{refExterna}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// ConsultarNumeracao: Consultar numeração da DPS. O próximo número e o primeiro número livre na SEFIN a partir dele. `consulta` é ok, inconclusiva (SEFIN ou certificado indisponível) ou esgotada (outro sistema emitindo na mesma série).
//
// GET /v1/empresas/{refExterna}/numeracao
func (r *Empresas) ConsultarNumeracao(ctx context.Context, refExterna string, opcoes ...Opcao) (*EmpresasConsultarNumeracaoResposta, error) {
	var saida EmpresasConsultarNumeracaoResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "GET", caminho: "/v1/empresas/{refExterna}/numeracao", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{refExterna}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// AjustarNumeracao: Avançar a numeração da DPS. Avança o próximo número (nunca volta). No máximo 1000000 números por ajuste.
//
// PUT /v1/empresas/{refExterna}/numeracao
func (r *Empresas) AjustarNumeracao(ctx context.Context, refExterna string, dados EmpresasAjustarNumeracaoDados, opcoes ...Opcao) (*EmpresasAjustarNumeracaoResposta, error) {
	var saida EmpresasAjustarNumeracaoResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "PUT", caminho: "/v1/empresas/{refExterna}/numeracao", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: true, idempotencia: false, resposta: "json"}, []string{refExterna}, dados, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// CriarLink: Gerar link para enviar o certificado. Gera um link de uso único para o cliente enviar o certificado A1 na página da Notas Core. O seu sistema nunca toca no certificado.
//
// POST /v1/empresas/{refExterna}/link-certificado
func (r *Certificado) CriarLink(ctx context.Context, refExterna string, opcoes ...Opcao) (*CertificadoCriarLinkResposta, error) {
	var saida CertificadoCriarLinkResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/empresas/{refExterna}/link-certificado", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{refExterna}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Consultar: Consultar certificado. `pronta` diz se a empresa já pode emitir (certificado ativo e dentro da validade).
//
// GET /v1/empresas/{refExterna}/certificado
func (r *Certificado) Consultar(ctx context.Context, refExterna string, opcoes ...Opcao) (*CertificadoConsultarResposta, error) {
	var saida CertificadoConsultarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "GET", caminho: "/v1/empresas/{refExterna}/certificado", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{refExterna}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Resumo: Resumo do mês. Quantidades e valores das notas do mês, sem os XMLs.
//
// GET /v1/empresas/{refExterna}/exportacoes/{competencia}
func (r *Exportacoes) Resumo(ctx context.Context, refExterna string, competencia string, opcoes ...Opcao) (*ExportacoesResumoResposta, error) {
	var saida ExportacoesResumoResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "GET", caminho: "/v1/empresas/{refExterna}/exportacoes/{competencia}", caminhoParams: []string{"refExterna", "competencia"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{refExterna, competencia}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// ResumoPDF: Resumo do mês em PDF. O mesmo resumo em PDF, para anexar ao e-mail do contador.
//
// GET /v1/empresas/{refExterna}/exportacoes/{competencia}/resumo.pdf
func (r *Exportacoes) ResumoPDF(ctx context.Context, refExterna string, competencia string, opcoes ...Opcao) ([]byte, error) {
	b, err := r.n.chamar(ctx, especificacao{metodo: "GET", caminho: "/v1/empresas/{refExterna}/exportacoes/{competencia}/resumo.pdf", caminhoParams: []string{"refExterna", "competencia"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "binario"}, []string{refExterna, competencia}, nil, opcoes)
	return b, err
}

// Criar: Criar link do pacote do mês. Cria o link do ZIP com os XMLs, o CSV e o resumo do mês. O link é o único segredo: quem o tem baixa até expirar. O `token` vem à parte para você montar o link no seu domínio.
//
// POST /v1/empresas/{refExterna}/exportacoes
func (r *Exportacoes) Criar(ctx context.Context, refExterna string, dados ExportacoesCriarDados, opcoes ...Opcao) (*ExportacoesCriarResposta, error) {
	var saida ExportacoesCriarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/empresas/{refExterna}/exportacoes", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: true, idempotencia: false, resposta: "json"}, []string{refExterna}, dados, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Revogar: Revogar links do pacote. Revoga na hora os links ainda válidos da empresa (ex.: o contador mudou).
//
// POST /v1/empresas/{refExterna}/exportacoes/revogar
func (r *Exportacoes) Revogar(ctx context.Context, refExterna string, dados ExportacoesRevogarDados, opcoes ...Opcao) (*ExportacoesRevogarResposta, error) {
	var saida ExportacoesRevogarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/empresas/{refExterna}/exportacoes/revogar", caminhoParams: []string{"refExterna"}, consulta: []string{}, corpo: true, idempotencia: false, resposta: "json"}, []string{refExterna}, dados, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Criar: Criar destino de webhook. Cadastra um endereço https para receber os eventos. O `segredo` da assinatura aparece só nesta resposta: guarde no seu cofre.
//
// POST /v1/webhooks
func (r *Webhooks) Criar(ctx context.Context, dados WebhooksCriarDados, opcoes ...Opcao) (*WebhooksCriarResposta, error) {
	var saida WebhooksCriarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/webhooks", caminhoParams: []string{}, consulta: []string{}, corpo: true, idempotencia: false, resposta: "json"}, []string{}, dados, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Listar: Listar destinos. Os destinos cadastrados neste ambiente (sem o segredo).
//
// GET /v1/webhooks
func (r *Webhooks) Listar(ctx context.Context, opcoes ...Opcao) (*WebhooksListarResposta, error) {
	var saida WebhooksListarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "GET", caminho: "/v1/webhooks", caminhoParams: []string{}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Apagar: Apagar destino. Desativa o destino: ele deixa de receber eventos.
//
// DELETE /v1/webhooks/{id}
func (r *Webhooks) Apagar(ctx context.Context, id string, opcoes ...Opcao) error {
	_, err := r.n.chamar(ctx, especificacao{metodo: "DELETE", caminho: "/v1/webhooks/{id}", caminhoParams: []string{"id"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "vazio"}, []string{id}, nil, opcoes)
	return err
}

// RotacionarSegredo: Girar o segredo. Gera um segredo novo na hora (exibido uma vez); o antigo deixa de valer.
//
// POST /v1/webhooks/{id}/rotacionar-segredo
func (r *Webhooks) RotacionarSegredo(ctx context.Context, id string, opcoes ...Opcao) (*WebhooksRotacionarSegredoResposta, error) {
	var saida WebhooksRotacionarSegredoResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/webhooks/{id}/rotacionar-segredo", caminhoParams: []string{"id"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{id}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// Testar: Enviar evento de teste. Envia o evento webhook.test ao destino. Nunca gera documento fiscal.
//
// POST /v1/webhooks/{id}/teste
func (r *Webhooks) Testar(ctx context.Context, id string, opcoes ...Opcao) (*WebhooksTestarResposta, error) {
	var saida WebhooksTestarResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/webhooks/{id}/teste", caminhoParams: []string{"id"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{id}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// ListarEntregas: Listar entregas. As 50 entregas mais recentes do destino, com o estado e a última resposta.
//
// GET /v1/webhooks/{id}/entregas
func (r *Webhooks) ListarEntregas(ctx context.Context, id string, opcoes ...Opcao) (*WebhooksListarEntregasResposta, error) {
	var saida WebhooksListarEntregasResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "GET", caminho: "/v1/webhooks/{id}/entregas", caminhoParams: []string{"id"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{id}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}

// ReenviarEntrega: Reenviar entrega. Reenvia uma entrega que FALHOU: o mesmo evento, com o mesmo id.
//
// POST /v1/webhooks/{id}/entregas/{entregaId}/reenviar
func (r *Webhooks) ReenviarEntrega(ctx context.Context, id string, entregaId string, opcoes ...Opcao) (*WebhooksReenviarEntregaResposta, error) {
	var saida WebhooksReenviarEntregaResposta
	if err := r.n.chamarJSON(ctx, especificacao{metodo: "POST", caminho: "/v1/webhooks/{id}/entregas/{entregaId}/reenviar", caminhoParams: []string{"id", "entregaId"}, consulta: []string{}, corpo: false, idempotencia: false, resposta: "json"}, []string{id, entregaId}, nil, opcoes, &saida); err != nil {
		return nil, err
	}
	return &saida, nil
}
