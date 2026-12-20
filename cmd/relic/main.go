package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
    // TODO: Vérifier les arguments disponibles.

    args := os.Args
    
    if len(args) != 3 || args[1] != "relic" {
        fmt.Println("relic help:")
        fmt.Println("relic list         listing all the repositories")
        fmt.Println("relic version      current version of relic")
        fmt.Println("relic help         list of all the avaible commands")
        os.Exit(1)
    }

    // TODO: Récupérer la commande.
    // TODO: Exécuter la commande correspondante.
    
    switch args[2] {
        
        case "version":
            fmt.Println("relic v"+version)
            os.Exit(0)
            
        case "list":
            fmt.Println("repositories...")
            os.Exit(0)

        case "help":
            fmt.Println("list         listing all the repositories")
            fmt.Println("version      current version of relic")
            fmt.Println("help         list of all the avaible commands")
            os.Exit(0)

        case "":
            fmt.Println("relic help:")
            fmt.Println("list         listing all the repositories")
            fmt.Println("version      current version of relic")
            fmt.Println("help         list of all the avaible commands")
            os.Exit(0)

        default:
            fmt.Println("relic help:")
            fmt.Println("list         listing all the repositories")
            fmt.Println("version      current version of relic")
            fmt.Println("help         list of all the avaible commands")
            os.Exit(1)
    }
    
}