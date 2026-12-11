package destinat

import (
	"main/tools"
	"testing"
)

/*
Prerequis Base SQL mantis
*/

func TestDestSql(t *testing.T) {

	de, err := NewDestSql("mantis")
	tools.TEcheck(t, err, "NewDestSql")
	defer de.Close()

	testDestination(t, de, "developer", "manager")
}
