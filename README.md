# s3du

Disk usage for S3 — like `du`, but for S3 buckets.

## Install

```bash
go install github.com/Liz4v/s3du@latest
```

Or build from source:

```bash
go build
```

## Usage

```
s3du [-xdu] <bucket>
```

AWS credentials are loaded from the default credential chain (environment variables, `~/.aws/credentials`, IAM role, etc.).

### Standard mode

Lists every object with its size in KiB:

```
$ s3du my-bucket
4       logs/2024/01/access.log
128     data/export.csv
```

### XDU mode

The `-xdu` flag produces hierarchical output with accumulated directory sizes, compatible with [xdu](https://github.com/vlasovskikh/xdu):

```
$ s3du -xdu my-bucket
4       my-bucket/logs/2024/01/access.log
4       my-bucket/logs/2024/01/
4       my-bucket/logs/2024/
4       my-bucket/logs/
128     my-bucket/data/export.csv
128     my-bucket/data/
132     my-bucket
```

## License

GNU General Public License v3 — see [LICENSE](LICENSE).
