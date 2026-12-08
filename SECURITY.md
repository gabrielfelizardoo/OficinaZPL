# Segurança

## Como avisar sobre uma falha

Achou uma falha de segurança na OficinaZPL? **Não abra uma issue pública**: ela fica visível para qualquer pessoa antes de existir uma correção.

Avise em particular pela aba **Security** do repositório: **[Report a vulnerability](https://github.com/gabrielfelizardoo/OficinaZPL/security/advisories/new)**. Só você e o mantenedor veem o aviso. Para usar, é preciso ter uma conta no GitHub, que é gratuita.

Conte:

- o que a falha permite fazer, e em qual parte do app;
- os passos para reproduzir;
- a versão da OficinaZPL (em **Configurações → Atualizações**) e o sistema.

A conversa segue pelo próprio aviso. A correção sai numa versão nova e, se você quiser, seu nome entra nos agradecimentos das notas da versão.

**Não mande dados reais de clientes**, nem no aviso privado. Use os arquivos da pasta [`exemplos`](exemplos/) ou etiquetas com dados inventados.

## Versões com correção

Só a **versão mais recente** recebe correções de segurança. A OficinaZPL procura atualizações sozinha. Se você usa uma versão antiga, atualize antes de relatar.

## O que mais interessa

As partes da OficinaZPL que recebem pedidos de fora do app:

- **Integração com sites**: a ponte em `127.0.0.1:9180`, que só aceita sites autorizados por quem está no computador.
- **Modo Browser Print**: a resposta no lugar do Zebra Browser Print, com certificado só para `localhost`.
- **Servidor na rede local** (impressão pelo celular e por outros PCs), protegido por PIN.
- **Atualização automática**: o app só instala arquivos que batem com a assinatura e o SHA-256 publicados em cada versão.
- **Leitura de arquivos**: ZPL, ZIP, PDF, planilhas e imagens abertos no app ou deixados na pasta monitorada.

**Fora do escopo:**
- falhas em impressoras, drivers ou no sistema operacional (avise o fabricante);
- ataques que exigem já ter controle do computador da pessoa.

---

## Reporting a vulnerability (English)

Please **do not open a public issue**. Report it privately through **[Report a vulnerability](https://github.com/gabrielfelizardoo/OficinaZPL/security/advisories/new)** in the repository's Security tab.

Include:
- what the issue allows;
- steps to reproduce;
- the OficinaZPL version and your operating system.

Only the latest release receives security fixes. Never include real customer data, even in a private report.
