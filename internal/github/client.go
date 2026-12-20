package github

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)


type License struct{
    SPDXID string `json:"spdxId"`
    Name string `json:"name"`
}


type Repository struct{
    NameWithOwner string `json:"nameWithOwner"`
    LicenseInfo *License `json:"licenseInfo"`
}

func ListRepositories(ctx context.Context)([]Repository,error){

    cmd := exec.CommandContext(
		ctx,
		"gh", "repo", "list",
		"--visibility", "public",
		"--source",
		"--no-archived",
		"--limit", "100",
		"--json", "nameWithOwner,licenseInfo",
	)

    output,err :=cmd.Output()
    if err != nil{
        return nil, fmt.Errorf("list repositories %w", err)
    }

    var repositories []Repository

    err = json.Unmarshal(output, &repositories)
    if err != nil{
        return nil, fmt.Errorf("decode repositories: %w", err)
    }

    return repositories, nil
    
    
}
