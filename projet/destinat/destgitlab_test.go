package destinat

import (
	"main/tools"
	"testing"
)

/*
Prerequis Gitlab
*/

func TestGitlab(t *testing.T) {

	de, err := NewDestGitlab()
	tools.TEcheck(t, err, "NewDestGitlab")
	defer de.Close()

	testDestination(t, de, "Developer", "Owner")
}
