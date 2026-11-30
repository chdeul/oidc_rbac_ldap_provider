package destinat

import (
	obj "main/objets"
	"main/tools"
	"os"
)

// Interface des types de destinations gérés
type Destination interface {

	// Fonctions élémentaires
	Name() string
	Close()

	// Search Project (or groups)
	SearchProjects(projet string) []*obj.Project
	CreateProject(prj *obj.Project) error
	UpdateProject(prj *obj.Project) error
	DeleteProject(prj *obj.Project) error

	// Crud Users
	SearchUsers(ident string) []*obj.User
	CreateUser(user *obj.User) error
	UpdateUser(user *obj.User) error
	DeleteUser(user *obj.User) error

	// RBAC : Association Projet/Utilisateur -> Rôle
	SearchUsersRole(prj *obj.Project) []*obj.User

	// Crud Roles
	GetRole(prj *obj.Project, user *obj.User) string
	CreateRole(prj *obj.Project, user *obj.User, role string) error
	UpdateRole(prj *obj.Project, user *obj.User, role string) error
	DeleteRole(prj *obj.Project, user *obj.User) error
}

// Construit des implementations de types de destinations  divers
//   - openldap ok
//   - rest api ok
//   - gitlab ok
//   - mantis ok
//   - sql base ok
//   - nextcloud
//   - alfresco
//   - nexus
//   - harbor
//   - jenkins
//   - sonarqube
//   - rancher
//   - argocd
//   - redmine
//   - etc.
func DestFactory(destname string) Destination {

	var err error
	var dest Destination

	typeCfg := findTypeCfg(destname)

	switch typeCfg {
	case "ldap":
		dest, err = NewDestLdap() // done
	case "gitlab":
		dest, err = NewDestGitlab() // done
	case "mantis":
		dest, err = NewDestMantis() // done
	case "nextcloud":
		dest, err = NewDestNextCloud() // in progress
	case "destsql":
		dest, err = NewDestSql(destname) // done
	case "destapi":
		dest, err = NewDestApi(destname) // done
	default:
		tools.Error("Unknown Destination %s", destname)
	}
	if err != nil {
		os.Exit(-1)
	}
	return dest
}

// Crée les implementations vers les outils de destinations
func DestFactories(tools []string) []Destination {

	tab := make([]Destination, len(tools))
	for i, tool := range tools {
		tab[i] = DestFactory(tool)
	}
	return tab
}

func DestCloseAll(dest []Destination) {

	for _, de := range dest {
		de.Close()
	}
}

// Catagory of dest configuration
func findTypeCfg(name string) string {
	if _, ok := tools.Cfg.Dest[name]; ok {
		return name
	} else if tools.Cfg.DestSql[name] != "" {
		return "destsql"
	} else if tools.Cfg.DestApi[name] != "" {
		return "destapi"
	}
	return "unknown"
}
