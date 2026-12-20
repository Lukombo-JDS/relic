package github

import (
	"fmt"
	"os/exec"
)


func ListRepositories()(string,error){

    cmd := exec.Command("gh", "repo", "list",
        "--visibility", "public",
        "--source",
        "--no-archived",
        "--limit", "100",)

    output, err := cmd.Output()
    if err != nil {
       return "", fmt.Errorf("list repositories: %w", err)
    }

    return string(output),nil
    
}