package util

import (
    "fmt"

    "github.com/beevik/etree"
)

func UpdateSDKVersion(pomPath, groupId, artifactId, newVersion string) error {
    doc := etree.NewDocument()
    if err := doc.ReadFromFile(pomPath); err != nil {
        return fmt.Errorf("error reading pom.xml file: %w", err)
    }

    for _, dep := range doc.FindElements("//dependency") {
        gid := dep.FindElement("groupId")
        aid := dep.FindElement("artifactId")
        ver := dep.FindElement("version")

        if gid != nil && aid != nil && gid.Text() == groupId && aid.Text() == artifactId {
            if ver != nil {
                ver.SetText(newVersion)
            } else {
                newVer := etree.NewElement("version")
                newVer.SetText(newVersion)
                dep.AddChild(newVer)
            }
            break
        }
    }

    return doc.WriteToFile(pomPath)
}
