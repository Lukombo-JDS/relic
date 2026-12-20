package main

import (
	"fmt"
	"os"

	"github.com/Lukombo-JDS/relic/cmd/relic"
	"github.com/Lukombo-JDS/relic/internal/github"
)

const version = "0.1.0"

func printHelp(){
    
    fmt.Println()
    fmt.Println("relic help:")
    fmt.Println("relic list         listing all the repositories")
    fmt.Println("relic version      current version of relic")
    fmt.Println("relic help         list of all the avaible commands")
    fmt.Println()
}

func main() {
    // TODO: Vérifier les arguments disponibles.

    args := os.Args
    
    if len(args) < 2 {
        printHelp()
        return
    }

    // TODO: Récupérer la commande.

    command := args[1]
    
    // TODO: Exécuter la commande correspondante.
    
    switch command {
        
        case "version":
            fmt.Println("relic v"+version)

        case "list":
            list,err:=github.ListRepositories()
            if err != nil {
                fmt.Fprintf(os.Stderr, "error: %v\n", err)
                os.Exit(1)
            }

            relic.PrintRepositories(list)

        case "help":
            printHelp()

        default:
            fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
            printHelp()
            os.Exit(1)
    }
    
}