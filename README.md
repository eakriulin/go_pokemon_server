# Go Pokemon API Server

A Go Pokemon API server with Docker support.

## Project Structure

This is a Go-based REST API server built with Chi.

```text
cmd/
└── server/
    └── main.go                  # Main entry point and dependency injection

internal/
├── controllers/                 # HTTP request handlers
│   ├── pokemon.go               # Pokemon controller with GetPokemon and GetTranslatedPokemon handlers
│   └── pokemon_test.go          # Controller tests
├── routers/                     # Route definitions
│   └── pokemon.go               # Pokemon route definitions (/pokemon/:name, /pokemon/translated/:name)
├── services/                    # App logic layer
│   ├── pokemon/                 # Service that owns Pokemon-related logic
│   │   ├── pokemon.go
│   │   └── pokemon_test.go
│   ├── apis/                    # External API integrations
│   │   ├── pokeapi/             # Service that deals with PokeAPI communication
│   │   │   ├── pokeapi.go
│   │   │   └── pokeapi_test.go
│   │   ├── funtranslations/     # Service that deals with FunTranslations communication
│   │   │   ├── funtranslations.go
│   │   │   └── funtranslations_test.go
│   │   └── utils.go             # API utilities
│   └── cache/                   # Caching service
│       ├── cache.go
│       └── cache_test.go
├── middleware/                  
│   └── middleware.go            # Middleware functions (ErrorHandler and ValidateNoQueryOrBody)
├── errors/                      
│   └── errors.go                # Custom error types (BadRequest, NotFound, InternalServerError)
├── types/                       
│   └── types.go                 # Shared type definitions
└── constants/                   
    └── constants.go             # Application constants
```

## Key Design Decisions and Further Considerations

- **Dependency Injection**: Dependencies are manually instantiated and passed explicitly to keep the implementation simple and transparent. In a larger projects, this would be managed by a dedicated DI library.

- **Caching / Storage Strategy**: For simplicity and ease of setup, an in-memory cache is used to memoize third-party API responses. This helps avoid hitting rate-limiting quotas and reduces the latency of our API. It also improves reliability, as the availability of third-party APIs cannot be guaranteed. For a production system, the in-memory cache would be replaced with Redis or even a database (relational or NoSQL) for persistence and horizontal scalability.

- **Retries for Third-Party API Calls**: Implemented retry logic for third-party API calls to handle transient failures.

- **Logging**: For simplicity, logging is implemented using the standard console output. In a production environment, this would be replaced with a structured logging solution (e.g. pino) and integrated with centralized log aggregation.

- **Testing Strategy**: Service-level behavior is tested by mocking third-party API responses. Server behavior is tested by mocking service dependencies. For a production-targeted system, additional end-to-end and integration tests would be added.

- **Input Validation**: Input validation is implemented manually for simplicity. In a larger project, this would likely be replaced with a dedicated validation library.

- **Linting and Formatting**: Linting and formatting tools are intentionally omitted for brevity. In a real-world codebase with multiple contributors, tools such as ESLint and Prettier would be essential to enforce consistency and reduce friction during code reviews.

- **Rate Limiting**: Rate limiting is not implemented in this assignment. A production system should implement IP-based or token-based rate limiting to prevent abuse of the API.

- **Graceful Shutdown**: Graceful shutdown handling is omitted. In production, the application should properly handle termination signals to close connections, flush logs, and clean up resources safely.

## Prerequisites for Running

- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

## Option 1: Run Using Docker Compose (Optional)

### Running the Server

Start the server on port 3000:

```bash
docker-compose up server
```

The API will be available at `http://localhost:3000`

### Running Tests

Execute the test suite:

```bash
docker-compose run --rm test
```

### Docker Compose Cleanup

Remove containers:

```bash
docker-compose down
```

Remove containers and images:

```bash
docker-compose down --rmi all
```

## Option 2: Run Using Docker Commands

### Build Images

Build the server image:

```bash
docker build -t go-pokemon-server .
```

Build the test image:

```bash
docker build -t go-pokemon-test -f Dockerfile.test .
```

### Run Server

```bash
docker run -d -p 3000:3000 --name go-pokemon-server go-pokemon-server
```

See logs:

```bash
docker logs -f go-pokemon-server
```

### Run Tests

```bash
docker run --rm --name go-pokemon-test go-pokemon-test
```

### Docker Commands Cleanup

Stop and remove containers:

```bash
docker stop go-pokemon-server
docker rm go-pokemon-server
docker rm go-pokemon-test
```

Remove images:

```bash
docker rmi go-pokemon-server go-pokemon-test
```