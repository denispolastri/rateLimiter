# Rate Limiter

Desafio técnico Rate Limiter para curso Pós GoExpert FullCycle.
Middleware HTTP em Go que limita requisições por IP ou por token `API_KEY`, usando Redis para contagem e bloqueio. A regra de negócio fica no caso de uso; a persistência é isolada por uma estratégia, permitindo substituir o Redis sem alterar o middleware.

## Executar com Docker Compose

```sh
docker compose up --build
```

O serviço fica disponível em `http://localhost:8080/` e o Redis em `localhost:6379`. Para parar os serviços, use `Ctrl+C`.

Para executar os testes automatizados usando Docker:

```sh
docker compose run --rm test
```

Também é possível executar localmente com Go 1.22+ e Redis:

```sh
go test ./...
go run ./cmd/ratelimiter
```

Uma cópia de referência das variáveis está em `.env.example`. O Compose lê automaticamente um arquivo `.env` na raiz do projeto.

## Configuração

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `HTTP_ADDRESS` | `:8080` | Endereço de escuta do servidor HTTP |
| `RATE_LIMIT` | `10` | Máximo de requisições por segundo para cada IP |
| `TOKEN_LIMITS` | vazio | Limites por token, no formato `token=limite,outro-token=limite` |
| `BLOCK_DURATION` | `15s` | Duração do bloqueio após exceder o limite (`time.ParseDuration`) |
| `REDIS_ADDR` | `localhost:6379` | Endereço do Redis |
| `REDIS_PASSWORD` | vazio | Senha do Redis |
| `REDIS_DB` | `0` | Índice do banco Redis |

O token é enviado no header `API_KEY`. Apenas tokens declarados em `TOKEN_LIMITS` recebem política própria; tokens não configurados seguem o limite por IP. Uma requisição com token configurado é contabilizada exclusivamente na chave do token, portanto sua política prevalece sobre a do IP.

Exemplo de `.env`:

```dotenv
RATE_LIMIT=10
BLOCK_DURATION=5m
TOKEN_LIMITS=premium-token=100,internal-token=50
REDIS_PASSWORD=
```

Ao exceder o limite, o Redis bloqueia a chave correspondente pelo período configurado. O middleware responde `429` com o corpo exato:

```text
you have reached the maximum number of requests or actions allowed within a certain time frame
```

Durante a execução, o console do servidor registra a inicialização, cada requisição HTTP, a política aplicada (IP ou token), a decisão do limitador e as operações relevantes no Redis, como incremento do contador, expiração da janela e aplicação/consulta de bloqueio. Os logs não incluem o valor do token.

## Testar o limite com `curl`

Inicie o servidor com limite de duas requisições por segundo. O token `premium-teste` terá limite próprio; tokens não configurados usarão o limite por IP:

```sh
RATE_LIMIT=2 TOKEN_LIMITS=premium-teste=2 BLOCK_DURATION=5s go run ./cmd/ratelimiter
```

Em outro terminal, execute cada bloco para testar um cenário. Em cada bloco, as duas primeiras respostas devem ser `200` e a terceira `429`:

Token configurado (política por token):

```sh
for i in 1 2 3; do
  curl -i -H 'API_KEY: premium-teste' http://localhost:8080/
done
```

Token não configurado (fallback para política por IP):

```sh
for i in 1 2 3; do
  curl -i -H 'API_KEY: outro-token' http://localhost:8080/
done
```

O token configurado e o limite por IP usam contadores independentes. Aguarde o bloqueio de cinco segundos expirar antes de repetir o mesmo cenário.

## Organização e estratégias

- `internal/entity`: contrato da estratégia de rate limit.
- `internal/usecase`: política de seleção entre token e IP.
- `internal/infra/redis`: estratégia Redis para contar, expirar janelas e aplicar bloqueios.
- `internal/infra/web`: middleware HTTP, desacoplado do mecanismo de persistência.
- `configs`: leitura e validação de configuração.
- `cmd/ratelimiter`: composição das dependências e inicialização do servidor.

Para trocar a persistência, implemente `entity.RateLimitStrategy` em um novo pacote de infraestrutura e injete a nova implementação na inicialização em `cmd/ratelimiter`. A implementação deve garantir a contagem por janela e o bloqueio para funcionar corretamente com múltiplas instâncias da aplicação.
