package destinat

import (
	"main/tools"
	"testing"
)

/*
Prerequis Forgejo   accessible
*/

func TestForgejo(t *testing.T) {

	de, err := NewDestForgejo()
	tools.TEcheck(t, err, "NewDestForgejo")
	defer de.Close()

	testDestination(t, de, "Member", "Leader")
}
