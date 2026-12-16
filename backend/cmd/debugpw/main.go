package main
import (
 "fmt"
 "os"
 identityservice "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
 "github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
 "time"
 "context"
)
func main(){
 db,err:=postgres.OpenWithSettings(os.Getenv("DATABASE_URL"),2,30*time.Minute); if err!=nil { panic(err) }
 defer db.Close()
 var hash string
 err=db.QueryRowContext(context.Background(),`select password_hash from users where email=$1`,"customer.completed@vendorsaathi.test").Scan(&hash)
 fmt.Println("hash err", err)
 ok,err := identityservice.VerifyPassword("Demo@12345", hash)
 fmt.Println("ok", ok, "err", err)
}
