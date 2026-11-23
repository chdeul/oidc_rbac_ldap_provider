package referent

import (
	"main/interf"
	obj "main/objets"
	"main/tools"
)

/*
 * Liste d'utilisateurs chargée à partir d'une api rest
 *  configurée depuis  restApi.yml    dans ./data
 */

type RefRest struct {
	cfg *interf.RestInputConfig
}

func NewRefRest() (*RefRest, error) {

	// Config yml : doit mapper sur un tableau de User
	var cfg interf.RestInputConfig
	err := tools.LoadAnyConfig(tools.Cfg.Ref.Path, &cfg)
	return &RefRest{cfg: &cfg}, err
}

func (rf *RefRest) Type() string {
	return "rest"
}

func (rf *RefRest) Close() {
	rf.cfg = nil
}

// Methode d'interface
func (rf *RefRest) SearchUser(id string) (table []*obj.User) {

	// Rien à chercher : retourne vide
	if id == "" {
		// Erreur interne
		return nil
	}
	// Catch exception de conversion
	defer func() {
		if r := recover(); r != nil {
			tools.Error("RestInput mal configuré %v", r)
			table = nil
		}
	}()
	// Appel rest avec remapping dynamique des données
	ret := interf.RestInputFct(rf.cfg, "GET", "users/"+id, nil)

	// Conversion array of map[string]string to array of User
	return obj.MapToUsers(ret)
}

// Methode d'interface
func (rf *RefRest) SearchGroup(gr string) (table []*obj.User) {

	// Rien à chercher : retourne vide
	if gr == "" {
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			tools.Error("RestInput mal configuré %v", r)
			table = nil
		}
	}()

	// Appel rest avec remapping
	ret := interf.RestInputFct(rf.cfg, "GET", "group/"+gr, nil)

	// Conversion array of map[string]string to array of User
	return obj.MapToUsers(ret)
}
