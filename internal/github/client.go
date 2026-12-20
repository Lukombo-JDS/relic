package github

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

func ExploitRepositories(repos []Repository){

    for _,r := range repos{

        license_info := r.LicenseInfo
        if license_info == nil{
            fmt.Printf("%s\t\t\tNo license detected\n",r.NameWithOwner)
        }else{
            fmt.Printf("%s\t\t\t%s\n",r.NameWithOwner,license_info.Name)
        }
    }
}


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