package github

import (
	"encoding/json"
	"fmt"
	"os/exec"
)


func ListRepositories()([]Repository,error){

    cmd := exec.Command("gh", "repo", "list",
        "--visibility", "public",
        "--source",
        "--no-archived",
        "--limit", "100",
        "--json", "nameWithOwner,licenseInfo",
    )

    var repositories []Repository

    output, err := cmd.Output()
    if err != nil {
       return nil, fmt.Errorf("list repositories: %w", err)
    }
    
    err = json.Unmarshal(output,&repositories)
    if err != nil {
        return nil, fmt.Errorf("decode repositories: %w", err)
    }

    return  repositories,nil
    
}