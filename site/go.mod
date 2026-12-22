// The website is a module of its own, with no Go code, so ./... never reaches
// its npm packages and `go install` never downloads it with claudes.
module github.com/uvw/claudes/site

go 1.27
