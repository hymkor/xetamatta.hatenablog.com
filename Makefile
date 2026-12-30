EXE=$(shell $(GO) env GOEXE)
BINARIES=$(foreach i,$(subst cmd/,,$(wildcard cmd/*)),$(i)$(EXE))

tools: $(BINARIES)
clean:
	rm $(BINARIES)

markdown-remote-image-to-local$(EXE): $(wildcard ./cmd/markdown-remote-image-to-local/*.go)
	go fmt $^
	go build ./$(dir $<)

markdown-fotolife-to-url$(EXE): $(wildcard ./cmd/markdown-fotolife-to-url/*.go)
	go fmt $^
	go build ./$(dir $<)

step2:
	pushd doc && \
	for i in *.md; do \
	    "$(CURDIR)/markdown-remote-image-to-local" -download $$i > $$i.tmp && \
	    mv $$i.tmp $$i ;\
	done ; \
	popd

step1:
	pushd doc && \
	for i in *.md; do \
	    "$(CURDIR)/markdown-fotolife-to-url" $$i | \
	    goawk -N raw -f "$(CURDIR)/addtitle.awk" > $$i.tmp && \
	    mv $$i.tmp $$i ;\
	done ;\
	popd

step0:
	[ -d doc ] || mkdir doc
	pushd doc && \
	htnblog.exe -2 export -header-start "<!--" -header-end "-->" && \
	popd
