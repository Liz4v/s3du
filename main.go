package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type object struct {
	key  string
	size int64
}

func main() {
	xduMode := flag.Bool("xdu", false, "output in xdu-compatible directory-grouped format")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: s3du [-xdu] <bucket>\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}
	bucket := flag.Arg(0)

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	client := s3.NewFromConfig(cfg)

	var objects []object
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

		if !*xduMode {
			for _, obj := range out.Contents {
				sizeKiB := (*obj.Size + 1023) / 1024
				fmt.Printf("%d\t%s\n", sizeKiB, *obj.Key)
			}
		} else {
			for _, obj := range out.Contents {
				objects = append(objects, object{key: *obj.Key, size: *obj.Size})
			}
		}

		if !*out.IsTruncated {
			break
		}
		continuationToken = out.NextContinuationToken
	}

	if *xduMode {
		printXdu(objects, bucket)
	}
}

func sizeKiB(bytes int64) int64 {
	return (bytes + 1023) / 1024
}

// dirOf returns the parent directory of a key, with trailing slash.
// For top-level keys it returns "".
func dirOf(key string) string {
	dir := path.Dir(key)
	if dir == "." {
		return ""
	}
	return dir + "/"
}

// ancestors returns all directory prefixes for a key, innermost first.
// e.g. "a/b/c/file.txt" -> ["a/b/c/", "a/b/", "a/"]
func ancestors(key string) []string {
	var result []string
	dir := dirOf(key)
	for dir != "" {
		result = append(result, dir)
		dir = dirOf(strings.TrimSuffix(dir, "/"))
	}
	return result
}

func printXdu(objects []object, bucket string) {
	sort.Slice(objects, func(i, j int) bool {
		return objects[i].key < objects[j].key
	})

	// Accumulate directory sizes and track explicit directory objects.
	dirSizes := make(map[string]int64)     // cumulative KiB per directory prefix
	dirExplicit := make(map[string]int64)  // KiB from explicit directory objects (keys ending in /)
	var files []object                     // non-directory objects only

	var rootTotal int64

	for _, obj := range objects {
		kib := sizeKiB(obj.size)
		rootTotal += kib

		if strings.HasSuffix(obj.key, "/") {
			// Explicit directory object — fold its size into the directory summary.
			dirExplicit[obj.key] += kib
			// Also accumulate into ancestor directories.
			for _, anc := range ancestors(strings.TrimSuffix(obj.key, "/")) {
				dirSizes[anc] += kib
			}
		} else {
			files = append(files, obj)
			for _, anc := range ancestors(obj.key) {
				dirSizes[anc] += kib
			}
		}
	}

	// Print in du order: iterate sorted files, emit directory summary lines
	// after the last file in each directory group.
	printed := make(map[string]bool)

	prefix := bucket + "/"

	for i, f := range files {
		fmt.Printf("%d\t%s%s\n", sizeKiB(f.size), prefix, f.key)

		// Determine which directories to close after this file.
		currentDir := dirOf(f.key)
		var nextDir string
		if i+1 < len(files) {
			nextDir = dirOf(files[i+1].key)
		}

		// Print summary lines for directories we're leaving.
		// Walk up from currentDir, printing any directory that the next file
		// is NOT inside of.
		dir := currentDir
		for dir != "" && !strings.HasPrefix(nextDir, dir) {
			if !printed[dir] {
				total := dirSizes[dir] + dirExplicit[dir]
				fmt.Printf("%d\t%s%s\n", total, prefix, dir)
				printed[dir] = true
			}
			dir = dirOf(strings.TrimSuffix(dir, "/"))
		}
	}

	// Print any remaining ancestor directories that weren't closed above
	// (can happen if there were only explicit directory objects in some paths).
	var remaining []string
	for dir := range dirSizes {
		if !printed[dir] {
			remaining = append(remaining, dir)
		}
	}
	// Also include explicit dirs not in dirSizes.
	for dir := range dirExplicit {
		if !printed[dir] && dirSizes[dir] == 0 {
			remaining = append(remaining, dir)
		}
	}
	// Sort deepest first.
	sort.Slice(remaining, func(i, j int) bool {
		ci := strings.Count(remaining[i], "/")
		cj := strings.Count(remaining[j], "/")
		if ci != cj {
			return ci > cj
		}
		return remaining[i] < remaining[j]
	})
	for _, dir := range remaining {
		total := dirSizes[dir] + dirExplicit[dir]
		fmt.Printf("%d\t%s%s\n", total, prefix, dir)
		printed[dir] = true
	}

	// Root total (bucket name).
	fmt.Printf("%d\t%s\n", rootTotal, bucket)
}
