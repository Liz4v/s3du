package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: s3du <bucket>\n")
		os.Exit(1)
	}
	bucket := os.Args[1]

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	client := s3.NewFromConfig(cfg)

	var continuationToken *string
	for {
		out, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
			Bucket:            &bucket,
			ContinuationToken: continuationToken,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

		for _, obj := range out.Contents {
			sizeKiB := (*obj.Size + 1023) / 1024 // round up like du
			fmt.Printf("%d\t%s\n", sizeKiB, *obj.Key)
		}

		if !*out.IsTruncated {
			break
		}
		continuationToken = out.NextContinuationToken
	}
}
