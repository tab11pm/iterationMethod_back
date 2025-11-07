dev:
	go run ./cmd/server

build:
	go build -o bin/iterapp ./cmd/server

test-cos:
	curl -sS -X POST localhost:8080/api/v1/root/solve \
	  -H "Content-Type: application/json" \
	  -d '{"method":"newton","f":"cos(x)-x","x0":1,"tol":1e-8,"maxIter":100,"useNumDer":true}' | jq
