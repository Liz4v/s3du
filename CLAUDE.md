# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

s3du is a CLI tool that reports disk usage for AWS S3 buckets, analogous to Unix `du`. It supports a standard per-object output mode and an `-xdu` flag for hierarchical directory-grouped output compatible with xdu.

## Build & Run

```bash
go build
./s3du <bucket-name>        # standard per-object output
./s3du -xdu <bucket-name>   # xdu-compatible hierarchical output
```

No Makefile, no tests, no linter configured. Standard `go build` is the only build step.

## Architecture

Single-file Go project (`main.go`). All logic lives in one package:

- **S3 listing**: Uses AWS SDK v2 `ListObjectsV2` with pagination to enumerate all objects in a bucket. Credentials come from the default AWS credential chain.
- **Standard mode**: Prints each object's size (KiB) and key, one per line.
- **XDU mode** (`-xdu`): Sorts objects alphabetically, accumulates each file's size into all ancestor directories via `ancestors()`, and prints directory totals after the last file in each group (deepest directories first).

Key functions: `dirOf()` extracts parent directory, `ancestors()` returns all prefix directories innermost-first, `printXdu()` handles the hierarchical accumulation and output, `sizeKiB()` converts bytes to KiB.

## Dependencies

- `github.com/aws/aws-sdk-go-v2/config` — AWS configuration/credentials
- `github.com/aws/aws-sdk-go-v2/service/s3` — S3 client
