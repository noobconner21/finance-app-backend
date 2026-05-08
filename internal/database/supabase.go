package database

import (
	"log"
	"os"

	"github.com/supabase-community/supabase-go"
)

var Client *supabase.Client

func InitSupabase() {
	supabaseUrl := os.Getenv("SUPABASE_URL")
	supabaceKey := os.Getenv("SUPABASE_KEY")

	if supabaseUrl == "" || supabaceKey == "" {
		log.Fatal("Supabase_Url and Supabase_Key must be set in .env")
	}

	var err error
	Client, err = supabase.NewClient(supabaseUrl, supabaceKey, nil)
	if err != nil {
		log.Fatalf("failed to connect to supabase: %v", err)
	}

}
