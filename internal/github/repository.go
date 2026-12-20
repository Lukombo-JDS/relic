package github


type License struct{
    Name string `json:"name"`
    SPDXID string `json:"spdxId"`
}

type Repository struct{
    NameWithOwner string `json:"nameWithOwner"`
    LicenseInfo *License `json:"licenseInfo"`
}
