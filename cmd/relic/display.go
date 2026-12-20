package relic

import (
	"github.com/Lukombo-JDS/relic/internal/github"
	"fmt"
)


func PrintRepositories(repos []github.Repository){


    for _,r := range repos{

        licenseInfo := r.LicenseInfo
        if licenseInfo == nil {
            fmt.Printf("%s\t\tNo license detected\n",r.NameWithOwner)
        }else{
            fmt.Printf("%s\t\t%s\n",r.NameWithOwner,licenseInfo.Name)
        }
    }
}