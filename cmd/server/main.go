package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/lehoooz/Baja-X-Blockchain/internal/blockchain"
	"github.com/lehoooz/Baja-X-Blockchain/internal/httpapi"
	"github.com/lehoooz/Baja-X-Blockchain/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "alamat server")
	dataPath := flag.String("data", "data/chain.json", "file penyimpanan rantai")
	flag.Parse()

	st := store.NewJSONStore(*dataPath)
	blocks, err := st.Load()
	if err != nil {
		log.Fatalf("gagal membaca data tersimpan: %v", err)
	}

	var chain *blockchain.Chain
	if len(blocks) > 0 {
		chain = blockchain.FromBlocks(blocks)
		log.Printf("rantai dipulihkan dari %s, %d blok", *dataPath, len(blocks))
	} else {
		chain = blockchain.NewChain()
		if err := st.Save(chain.Blocks()); err != nil {
			log.Fatalf("gagal menyimpan rantai awal: %v", err)
		}
	}

	server := httpapi.NewServer(chain, st)
	log.Printf("Node blockchain Baja-X jalan di http://localhost%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, server.Handler()))
}
