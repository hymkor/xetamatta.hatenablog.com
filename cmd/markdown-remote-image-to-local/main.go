package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"

	"github.com/hymkor/exregexp-go"
)

var rxImgLink = regexp.MustCompile(
	`(?is)\!\[(.*?)\]\((http.*?\.(?:(?:jpg)|(?:gif)|(?:png)))\)`)

var flagDownload = flag.Bool("download", false, "Download pictures into .files directory")

func curl(url, fname string) error {
	println(url, "=>", fname)

	dir := filepath.Dir(fname)
	stat, err := os.Stat(dir)
	if os.IsNotExist(err) {
		if err := os.Mkdir(dir, 0777); err != nil {
			return fmt.Errorf("mkdir %s: %w", dir, err)
		}
	} else if !stat.IsDir() {
		return fmt.Errorf("not dir: %s", dir)
	}

	w, err := os.Create(fname)
	if err != nil {
		return err
	}
	defer w.Close()

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	io.Copy(w, res.Body)
	res.Body.Close()

	if res.StatusCode > 299 {
		return fmt.Errorf("%s: Response failed with status code: %d", url, res.StatusCode)
	}
	return nil
}

func mains(args []string) error {
	for _, arg1 := range args {
		fnames, err := filepath.Glob(arg1)
		if err != nil {
			fnames = []string{arg1}
		}
		for _, fname1 := range fnames {
			source, err := os.ReadFile(fname1)
			if err != nil {
				return err
			}
			filesDirAbs := fname1[:len(fname1)-len(filepath.Ext(fname1))] +
				".files"
			filesDirRel := filepath.Base(filesDirAbs)
			source = exregexp.ReplaceAllSubmatchFunc(
				rxImgLink,
				source,
				func(m [][]byte) []byte {
					url := string(m[2])
					name := path.Base(url)
					attachment := filepath.Join(filesDirAbs, name)
					if *flagDownload {
						curl(url, attachment)
					} else {
						fmt.Fprintf(os.Stderr, "Requires %s\n  from %s\n",
							attachment,
							url)
					}
					return []byte(
						fmt.Sprintf("![%s](%s/%s)",
							string(m[1]),
							filesDirRel,
							name))
				})
			os.Stdout.Write(source)
		}
	}
	return nil
}

func main() {
	flag.Parse()
	if err := mains(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
