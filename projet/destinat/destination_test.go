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

	tools.Tcheck(t, de, "NewDestXxxxx")

	// users methods
	cuser := obj.User{Uid: "99", Identifiant: "xxxxx", NomComplet: "X Xxxx", AdresseMail: "xx@xxx.fr"}
	err := de.CreateUser(&cuser)
	tools.TEcheck(t, err, "create user")

	user := de.SearchUser("xxxxx") // 3 letters min, no pattern
	tools.Tcheck(t, user, "search user")
	tools.Tcheck(t, user.AdresseMail == "xx@xxx.fr", "search user")

	cuser.AdresseMail = "zz@xyz.fr"
	cuser.NomComplet = "Z XYZ"
	err = de.UpdateUser(&cuser)
	tools.TEcheck(t, err, "update user")

	user = de.SearchUser("xxxxx") // 3 letters min, no pattern
	tools.Tcheck(t, user, "search user")
	tools.Tcheck(t, user.AdresseMail == "zz@xyz.fr", "update user")
	tools.Tcheck(t, user.NomComplet == "Z XYZ", "update user")

	// projects methods
	cprj := obj.Project{Pid: "9", Identifiant: "Mon_Projet", Description: "C'est ton projet ..."}
	err = de.CreateProject(&cprj)
	tools.TEcheck(t, err, "create project")

	prj := de.SearchProject("Mon_Projet")
	tools.Tcheck(t, prj, "search project")
	tools.Tcheck(t, prj.Visibilite == "public", "type visibilité")

	prj.Description = "C'est mon projet !"
	prj.Visibilite = "private"
	err = de.UpdateProject(prj)
	tools.TEcheck(t, err, "update project")

	prj = de.SearchProject("Mon_Projet")
	tools.Tcheck(t, prj, "search project")
	tools.Tcheck(t, prj.Description == "C'est mon projet !", "search projects")
	tools.Tcheck(t, prj.Visibilite == "private", "type visibilité")

	// roles methods
	err = de.CreateRole(prj, user, role1)
	tools.TEcheck(t, err, "create role")

	err = de.UpdateRole(prj, user, role2)
	tools.TEcheck(t, err, "update role")

	role := de.GetRole(prj, user)
	tools.Tcheck(t, role, "get role")
	tools.Tcheck(t, role == role2, "get role")

	urs := de.SearchUsersRole(prj)
	tools.Tcheck(t, urs, "get role")
	tools.Tcheck(t, urs[0].Roles == role2, "get role")

	err = de.DeleteRole(prj, user)
	tools.TEcheck(t, err, "delete role")

	// Clean
	err = de.DeleteUser(user)
	tools.TEcheck(t, err, "delete user")

	err = de.DeleteProject(prj)
	tools.TEcheck(t, err, "delete project")

}
