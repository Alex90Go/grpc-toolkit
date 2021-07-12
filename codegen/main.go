// Command main — protoc-gen-go wrapper that pins the
// output layout to gen/<package> for every service.
package main

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintln(os.Stderr,
            "usage: codegen <proto files...>")
        os.Exit(2)
    }
    files := os.Args[1:]
    out := "gen"
    if err := run("protoc",
            "--go_out="+out,
            "--go_opt=module=grpc-toolkit",
            "--proto_path=proto",
            files...); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    fmt.Println("generated into", out)
}

func run(name string, args ...string) error {
    cmd := exec.Command(name, args...)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Run()
}

var _ = filepath.Join
var _ = strings.TrimSpace
