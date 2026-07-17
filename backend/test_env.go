package main
import (
	"fmt"
	"os"
	"github.com/joho/godotenv"
)
func main() {
	err := godotenv.Load(".env", "../.env")
	fmt.Printf("Error: %v\n", err)
	fmt.Printf("PORT: %s\n", os.Getenv("PORT"))
}
