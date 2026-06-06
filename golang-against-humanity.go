package main
 
import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
)
 
type WhiteCard struct {
	Text string `json:"text"`
	Pack int    `json:"pack"`
}
 
type BlackCard struct {
	Text string `json:"text"`
	Pick int    `json:"pick"`
	Pack int    `json:"pack"`
}
 
type Pack struct {
	Name   string      `json:"name"`
	White  []WhiteCard `json:"white"`
	Black  []BlackCard `json:"black"`
	Official bool      `json:"official"`
}
 
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: cah <path-to-json>")
		os.Exit(1)
	}
 
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read file: %v\n", err)
		os.Exit(1)
	}
 
	var packs []Pack
	if err := json.Unmarshal(data, &packs); err != nil {
		fmt.Fprintf(os.Stderr, "cannot parse JSON: %v\n", err)
		os.Exit(1)
	}
 
	var allWhite []WhiteCard
	var allBlack []BlackCard
	for _, p := range packs {
		allWhite = append(allWhite, p.White...)
		allBlack = append(allBlack, p.Black...)
	}
 
	if len(allWhite) == 0 || len(allBlack) == 0 {
		fmt.Fprintln(os.Stderr, "no cards found, something is wrong")
		os.Exit(1)
	}
 
	black := allBlack[rand.Intn(len(allBlack))]
 
	fmt.Printf("⬛ BLACK  [pick %d]: %s\n", black.Pick, black.Text)
	for range black.Pick {
		white := allWhite[rand.Intn(len(allWhite))]
		fmt.Printf("⬜ WHITE          : %s\n", white.Text)
	}
	fmt.Printf("\nTotal cards across %d packs: %d white, %d black\n",
		len(packs), len(allWhite), len(allBlack))
}
