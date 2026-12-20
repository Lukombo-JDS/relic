package license

import (
	"embed"
	"errors"
	"fmt"
)

//go:embed templates/*.txt

var templates embed.FS

var ErrUnsupportedLicense = errors.New("unsupported license")

func GetLicense(id string) ([]byte, error) {

    switch id {
        case "Unlicense":
            
        default:
            return nil,fmt.Errorf("get license: %w",ErrUnsupportedLicense)
            
    }

    content, err := templates.ReadFile("templates/"+id+".txt")
    if err!=nil {
       return nil,fmt.Errorf("get license: %w", err)
    }

    return content,nil
}
