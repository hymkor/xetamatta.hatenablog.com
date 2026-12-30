package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/hymkor/exregexp-go"
)

func writePhotoFileName(photoId string, buf io.Writer) {
	io.WriteString(buf, photoId[:len(photoId)-1])
	switch photoId[len(photoId)-1] {
	case 'p':
		io.WriteString(buf, ".png")
	case 'g':
		io.WriteString(buf, ".gif")
	case 'j':
		io.WriteString(buf, ".jpg")
	default:
		buf.Write([]byte{photoId[len(photoId)-1]})
	}
}

func writePhotoURL(userId, photoId string, buf io.Writer) {
	fmt.Fprintf(buf,
		"https://cdn-ak.f.st-hatena.com/images/fotolife/%c/%s/%s/",
		userId[0],
		userId,
		photoId[:8])
	writePhotoFileName(photoId, buf)
}

func writePhotoAnchor(userId, photoId string, buf io.Writer) {
	io.WriteString(buf, "![](")
	writePhotoURL(userId, photoId, buf)
	buf.Write([]byte{')'})
}

var rxPhoto = regexp.MustCompile(`\[f:id:(\w+):(\w+):\w+\]`)

func replace(text []byte) []byte {
	return exregexp.ReplaceAllSubmatchFunc(
		rxPhoto,
		text,
		func(m [][]byte) []byte {
			var buf bytes.Buffer
			writePhotoAnchor(string(m[1]), string(m[2]), &buf)
			return buf.Bytes()
		})
}

func mains(args []string) error {
	for _, arg1 := range args {
		fnames, err := filepath.Glob(arg1)
		if err != nil || len(fnames) <= 0 {
			fnames = []string{arg1}
		}
		for _, fname1 := range fnames {
			text, err := os.ReadFile(fname1)
			if err != nil {
				return err
			}
			text = replace(text)
			os.Stdout.Write(text)
		}
	}
	return nil
}

func main() {
	if err := mains(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
