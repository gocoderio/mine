# mine

A small Go program that shows how Bitcoin proof of work works, using only the standard library.

It does two things:

1. **Verifies the genesis block.** Rebuilds the 80-byte header, double-SHA-256 hashes it, and checks the result against the target and the known genesis hash.
2. **Mines a toy block.** Builds a block on top of genesis and tries nonces until the hash has at least 20 leading zero bits, then reports the hash rate and how long a real difficulty 1 block would take at that speed.

## Run

```sh
go run .
```

Requires Go 1.24.1 or later. The toy block takes about 1.5 million hashes, which is well under a second when run natively on a recent laptop. In WebAssembly in Safari on an M2 MacBook Pro, give it about 60 seconds.

## Notes

- This is for learning. It doesn't connect to the Bitcoin network, and it mines on a single core.
- To change the toy difficulty, edit `want` in `main.go`. Each extra bit doubles the expected work.
