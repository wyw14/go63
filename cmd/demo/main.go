package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go63/record"
	"example.com/go63/resolver"
)

func main() {
	v := record.DNSRecord{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := resolver.Process(context.Background(), []record.DNSRecord{v}, func(got record.DNSRecord) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
