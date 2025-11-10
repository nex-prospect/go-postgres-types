# Setup Instructions

## 📦 Como fazer upload para o GitHub

### 1. Criar repositório no GitHub

1. Acesse [GitHub](https://github.com) e faça login
2. Clique em "New repository" (botão verde)
3. Configure:
   - **Repository name**: `go-postgres-types`
   - **Description**: "Custom Go types for seamless PostgreSQL array handling with GORM"
   - **Visibility**: Public (ou Private se preferir)
   - **NÃO** marque "Add a README file" (já temos um)
   - **NÃO** marque "Add .gitignore" (já temos um)
   - **License**: MIT (ou deixe em branco, já temos)
4. Clique em "Create repository"

### 2. Fazer upload dos arquivos

No terminal, navegue até o diretório do projeto:

```bash
cd /home/is_me/go/src/github.com/nex-prospect/shared/go-postgres-types
```

Inicialize o git e faça o primeiro commit:

```bash
# Inicializar repositório git
git init

# Adicionar todos os arquivos
git add .

# Fazer o primeiro commit
git commit -m "Initial commit: Add UUIDArray type with full PostgreSQL support

- Implement sql.Scanner and driver.Valuer interfaces
- Add comprehensive test suite (94.9% coverage)
- Include helper methods (Contains, Len, IsEmpty, etc.)
- Add documentation, examples, and CI/CD workflow"

# Adicionar o remote (substitua YOUR_USERNAME pelo seu username)
git remote add origin https://github.com/YOUR_USERNAME/go-postgres-types.git

# Fazer push
git branch -M main
git push -u origin main
```

### 3. Atualizar as referências

Após criar o repositório, você precisará atualizar algumas referências:

#### 3.1 No README.md

Substitua `YOUR_USERNAME` pelo seu username do GitHub:

```bash
sed -i 's/YOUR_USERNAME/seu-username/g' README.md
```

#### 3.2 No go.mod

```bash
sed -i 's/YOUR_USERNAME/seu-username/g' go.mod
```

#### 3.3 No exemplo (_examples/gorm_example.go)

```bash
sed -i 's/YOUR_USERNAME/seu-username/g' _examples/gorm_example.go
```

Depois, faça commit das mudanças:

```bash
git add .
git commit -m "Update GitHub username references"
git push
```

### 4. Configurar tags de versão

Crie a primeira versão:

```bash
git tag -a v1.0.0 -m "Release v1.0.0: Initial release with UUIDArray support"
git push origin v1.0.0
```

### 5. Ativar GitHub Actions (Opcional)

Se o repositório for público, o GitHub Actions será ativado automaticamente. Você verá os testes rodando na aba "Actions" do repositório.

### 6. Adicionar badges (Opcional)

Após o primeiro build do GitHub Actions, você pode adicionar badges ao README:

- **Go Report Card**: Acesse https://goreportcard.com/ e adicione seu repo
- **Codecov**: Acesse https://codecov.io/ e conecte seu repo (se quiser cobertura)

## 🚀 Como usar no projeto

Depois de fazer upload, você pode usar nos seus microserviços:

```bash
# No core-service
cd /home/is_me/go/src/github.com/nex-prospect/core-service
go get github.com/YOUR_USERNAME/go-postgres-types

# No message-service
cd /home/is_me/go/src/github.com/nex-prospect/message-service
go get github.com/YOUR_USERNAME/go-postgres-types
```

Então, atualize os imports:

```go
import "github.com/YOUR_USERNAME/go-postgres-types/postgres"

type ConversationListItem struct {
    LeadTagIDs postgres.UUIDArray `json:"lead_tag_ids,omitempty"`
}
```

## 📝 Próximos passos

1. ✅ Criar repositório no GitHub
2. ✅ Fazer upload dos arquivos
3. ✅ Atualizar referências de username
4. ✅ Criar tag v1.0.0
5. 🔄 Me passar o link do repositório
6. 🔄 Eu farei a refatoração nos microserviços

## ❓ Perguntas?

Se tiver alguma dúvida durante o processo, me avise!
