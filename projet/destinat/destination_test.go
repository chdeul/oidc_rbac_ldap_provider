package destinat

import (
	obj "main/objets"
	"main/tools"
	"os"
	"testing"
)

// Commun package
func TestMain(m *testing.M) {
	tools.LoadConfig("data/test/config.yml")
	os.Exit(m.Run())
}

// Common test Function  for all destination
func testDestination(t *testing.T, de Destination, role1, role2 string) {

	tools.Recover()

	tools.Tcheck(t, de, "new dest")

	// users methods
	user := &obj.User{Uid: "99", Identifiant: "test_user", NomComplet: "Test GO-LANG", AdresseMail: "test.go@pc.local"}
	err := de.CreateUser(user)
	tools.TEcheck(t, err, "create user")

	user = de.SearchUser("test_user")
	tools.Tcheck(t, user, "search user")
	if de.Name() != "portainer" {
		tools.Tcheck(t, user.AdresseMail == "test.go@pc.local", "search user")
	}
	user.AdresseMail = "test_new.go@pc.local"
	user.NomComplet = "Test-New GO-LANG"
	err = de.UpdateUser(user)
	tools.TEcheck(t, err, "update user")

	user = de.SearchUser("test_user")
	tools.Tcheck(t, user, "search user")
	if de.Name() != "gitlab" && de.Name() != "portainer" {
		tools.Tcheck(t, user.AdresseMail == "test_new.go@pc.local", "update user")
	}
	if de.Name() != "portainer" {
		tools.Tcheck(t, user.NomComplet == "Test-New GO-LANG", "update user")
	}
	// projects methods
	prj := &obj.Project{Pid: "9", Identifiant: "test_prj", NomComplet: "Test From Go-lang", Description: "Hello world ...\nEnd", Visibilite: "internal"}
	err = de.CreateProject(prj)
	tools.TEcheck(t, err, "create project")

	prj = de.SearchProject("test_prj")
	tools.Tcheck(t, prj, "search project")
	tools.Tcheck(t, prj.Visibilite != "private", "visibility")

	prj.Description = "Hello world ...\nNew End"
	prj.Visibilite = "private"
	err = de.UpdateProject(prj)
	tools.TEcheck(t, err, "update project")

	prj = de.SearchProject("test_prj")
	tools.Tcheck(t, prj, "search project")
	tools.Tcheck(t, prj.Description == "Hello world ...\nNew End", "search projects")
	if de.Name() != "portainer" {
		tools.Tcheck(t, prj.Visibilite == "private", "visibility")
	}
	// roles methods
	err = de.CreateRole(prj, user, role1)
	tools.TEcheck(t, err, "create role")

	err = de.UpdateRole(prj, user, role2)
	tools.TEcheck(t, err, "update role")

	role := de.GetRole(prj, user)
	tools.Tcheck(t, role, "get role")
	tools.Tcheck(t, role == role2, "get role")

	urs := de.SearchUsersRole(prj)
	tools.Tcheck(t, urs, "search users role")
	if len(urs) > 0 {
		tools.Tcheck(t, urs[0].Roles == role2, "get role")
	}
	err = de.DeleteRole(prj, user)
	tools.TEcheck(t, err, "delete role")

	// defer Clean
	err = de.DeleteUser(user)
	tools.TEcheck(t, err, "delete user")

	err = de.DeleteProject(prj)
	tools.TEcheck(t, err, "delete project")
}
