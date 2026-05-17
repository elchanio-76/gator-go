package main

import (
	"fmt"
	_ "log"
	_ "net/http"
	
	"gator-go/internal/config"
)

func main() {
	cfg := config.Read()
	cfg.SetUser("elchanio-76")
	cfg = config.Read()
	fmt.Printf("%v",cfg)
}
