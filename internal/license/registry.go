package license

import (
	"embed"
	"fmt"
)


var templates embed.FS

func Get(id string)([]byte, error){

    switch id {
        case "MIT", "Apache-2.0", "GPL-3.0-only", "Unlicense":
        default:
            return nil, fmt.Errorf("unsupported license: %s", id)
    }

    return templates.ReadFile("templates/" + id + ".txt")
    
}