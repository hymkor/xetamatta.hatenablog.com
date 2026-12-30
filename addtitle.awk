/^Title: /{
    print "#",substr($$0,length("Title: "))
}

{
    text[NR] = $$0
}

END{
    for(i=1 ; i <= NR ; i++){
        print text[i]
    }
}
