package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func printHelp(){
    fmt.Println("relic help:")
    fmt.Println("relic list         listing all the repositories")
    fmt.Println("relic version      current version of relic")
    fmt.Println("relic help         list of all the avaible commands")
}

func main() {
    // TODO: Vérifier les arguments disponibles.

    args := os.Args
    
    if len(args) != 3 || args[1] != "relic" {
        printHelp()
        os.Exit(1)
    }

    // TODO: Récupérer la commande.

    command := args[2]
    
    // TODO: Exécuter la commande correspondante.
    
    switch command {
        
        case "version":
            fmt.Println("relic v"+version)
            os.Exit(0)
            
        case "list":
            fmt.Println("repositories...")
            os.Exit(0)

        case "help":
            printHelp()
            os.Exit(0)

        default:
            printHelp()
            os.Exit(1)
    }
    
}