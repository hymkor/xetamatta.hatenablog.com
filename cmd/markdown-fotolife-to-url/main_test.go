package main

import (
	"strings"
	"testing"
)

// source := `f:id:zetamatta:20261220223853p:image`
// <a href="https://f.hatena.ne.jp/zetamatta/20261220223853"><img src="https://cdn-ak.f.st-hatena.com/images/fotolife/z/zetamatta/20261220/20261220223853.png" alt="20261220223853"></a>

func TestWritePhotoFileName(t *testing.T) {
	// expect := `[![20261220223853](https://cdn-ak.f.st-hatena.com/images/fotolife/z/zetamatta/20261220/20261220223853.png)](https://f.hatena.ne.jp/zetamatta/20261220223853)`
	source := "20261220223853p"
	expect := "20261220223853.png"
	var buf strings.Builder
	writePhotoFileName(source, &buf)
	result := buf.String()
	if expect != result {
		t.Fatalf("expect %#v, but %#v", expect, result)
	}
}

func TestWritePhotoURL(t *testing.T) {
	expect := "https://cdn-ak.f.st-hatena.com/images/fotolife/z/zetamatta/20261220/20261220223853.png"
	var buf strings.Builder
	writePhotoURL("zetamatta", "20261220223853p", &buf)
	result := buf.String()
	if expect != result {
		t.Fatalf("expect %#v, but %#v", expect, result)
	}
}
