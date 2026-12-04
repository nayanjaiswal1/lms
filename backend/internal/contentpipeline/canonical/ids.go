package canonical

import "github.com/google/uuid"

var Namespace = uuid.MustParse("d103a75d-059a-4aa1-ad6e-faffdc931000")

func ID(idKey, suffix string) string {
	return uuid.NewSHA1(Namespace, []byte(idKey+":"+suffix)).String()
}

func LabBlockID(key string) string { return ID(key, "lab_block") }

func LabBlockVersionID(key, version string) string { return ID(key+"@"+version, "lab_block_version") }

func LabRecipeID(labIDKey string) string { return ID(labIDKey, "recipe") }
