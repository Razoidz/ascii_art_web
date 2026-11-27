package main
import(
	"log"
	"embed"
	"html/template"
	"strings"
	"fmt"
	"net/http"
)
var content embed.FS

type PageData 