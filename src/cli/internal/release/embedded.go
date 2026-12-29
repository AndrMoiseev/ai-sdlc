//go:build sdd_bundle

package release

import _ "embed"

//go:embed skills.zip
var archive []byte

func init() { embeddedSkills = archive }
