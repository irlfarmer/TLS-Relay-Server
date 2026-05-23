package main

import (
    "fmt"
    "github.com/bogdanfinn/tls-client/profiles"
)

func main() {
    for k := range profiles.MappedTLSClients {
        fmt.Println(k)
    }
}
