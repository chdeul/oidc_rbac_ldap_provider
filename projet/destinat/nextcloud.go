package destinat

import (
	obj "main/objets"
	"main/tools"
	"strconv"
	"strings"

	"resty.dev/v3"
)

/*
 * NextCloud bugs tracker : projects, users, rbac
 */

type DestNextCloud struct {
	cfg *tools.DestCfg
	mbt *resty.Client
	api string
}

func (de *DestNextCloud) Name() string {
	return "nextcloud"
}

func NewDestNextCloud() (*DestNextCloud, error) {

	// Charge la configuration
	cfg := tools.Cfg.Dest["nextcloud"]
	if tools.Check(cfg) {
		// cree le client d'API Rest NextCloud
		client := resty.New().SetDebug(true)

		// ocs/v2.php
		client.SetHeader("Authorization", cfg.TokenPasswd)
		client.SetHeader("OCS-APIRequest", "true")
		client.SetHeader("Accept", "application/json")

		// Trust nextcloud cert if any
		tools.RestyLoadTrustedCertFiles(client, cfg.CertFile, cfg.Insecure)

		// Memorize configuration
		dest := DestNextCloud{cfg: &cfg, mbt: client}
		dest.api = dest.cfg.BaseUrl + dest.cfg.IdentAccess
		return &dest, nil
	}
	return nil, nil
}

func (de *DestNextCloud) Close() {
	if de.cfg != nil {
		de.mbt.Close()
		de.cfg = nil
	}
}

// nextcloud projects methodes
//   project = Directory(files) + Deck(tickets,kanban,gantt) +  group (of users)
//   users
//   roles : partage on files = read/write, read, custom()
//          partage on deck  = read, read/write, partage, gerer , 1 proprio
//          inclus  ou  admin de groupe

func (de *DestNextCloud) SearchUsersRole(prj *obj.Project) []*obj.User {

	var result struct {
		Users []struct {
			Id       int    `json:"id"`
			Name     string `json:"name"`
			RealName string `json:"real_name"`
			Email    string `json:"email"`
			Level    struct {
				Name string `json:"name"`
			} `json:"access_level"`
		} `json:"users"`
	}
	resp, err := de.mbt.R().
		SetPathParam("pid", prj.Pid).
		SetResult(&result).
		Get(de.api + "/projects/{pid}/users")

	if err != nil {
		tools.Error("Role utilisateurs nextcloud %v", err)
		return nil
	}
	if resp.StatusCode() != 200 {
		tools.Error("Role utilisateurs nextcloud %s", resp.String())
		return nil
	}

	// TODO : Enlever les users avec droits par défaut ?

	tab := make([]*obj.User, len(result.Users))
	for i, r := range result.Users {
		u := new(obj.User)
		u.Uid = strconv.Itoa(r.Id)
		u.Identifiant = r.Name
		u.NomComplet = r.RealName
		u.AdresseMail = r.Email
		u.Roles = r.Level.Name
		tab[i] = u
	}
	return tab
}

func (de *DestNextCloud) SearchProjects(projet string) []*obj.Project {

	// Chercher le projet à partir de son nom flou  TODO : contains -> pattern matching *_%?

	// Table de la réponse nextcloud
	var result struct {
		Ocs struct {
			Data []struct {
				Id    string `json:"id"`
				Type  string `json:"item_type"`
				Path  string `json:"path"`
				Label string `json:"label"`
				Share string `json:"share_with_displayname"`
			} `json:"data"`
		} `json:"ocs"`
	}

	// Chercher les projets : dossier à la racines
	resp, err := de.mbt.R(). // &subfiles=true&shared_with_me=true
					SetResult(&result).
					Get(de.api + "apps/files_sharing/api/v1/shares?path=")

	if err != nil {
		tools.Error("Recherche projet nextcloud %v", err)
		return nil
	}
	// Match en Table rendue
	var tab []*obj.Project
	if resp.StatusCode() == 200 { // Search ok
		for _, p := range result.Ocs.Data {

			//  "/projet"   partagé avec group  "projet"
			nom := p.Path[1:]
			if p.Type == "folder" && nom == p.Share && strings.Contains(nom, projet) {
				tab = append(tab, obj.NewProject(p.Id, nom, nom, "", ""))
			}
		}
	} else {
		tools.Error("Recherche projet nextcloud %s", resp.String())
		return nil
	}
	return tab
}

func (de *DestNextCloud) CreateProject(prj *obj.Project) error {
	/*
		Groupe projet
		Dossier /projet   partagé avec groupe
		option: Deck ( kanban, gannt, tickets )  partagé avec groupe
	*/

	return nil
}

func (de *DestNextCloud) UpdateProject(prj *obj.Project) error {
	// disable project si possible
	return nil
}

func (de *DestNextCloud) DeleteProject(prj *obj.Project) error {

	// Juste pour test,
	return nil
}

// nextcloud users methodes

func (de *DestNextCloud) SearchUsers(ident string) []*obj.User {

	// Table de la réponse
	var result struct {
		Ocs struct {
			Data struct {
				Users map[string]struct {
					Id      string `json:"id"`
					Name    string `json:"displayname"`
					Email   string `json:"email"`
					Enabled bool   `json:"enabled"`
				} `json:"users"`
			} `json:"data"`
		} `json:"ocs"`
	}

	// Chercher cet utilisateur  ( exact )
	resp, err := de.mbt.R().
		SetPathParam("name", ident).
		SetResult(&result).
		Get(de.api + "/cloud/users/details?search={name}") // &enabled=true et false

	if err != nil {
		tools.Error("Recherche utilisateur nextcloud %v", err)
		return nil
	}

	// Conversion en Table de 1 rendue
	var tab []*obj.User
	if resp.StatusCode() == 200 { // Search ok
		for ident, u := range result.Ocs.Data.Users {
			// disabled si inactif
			roles := ""
			if !u.Enabled {
				roles = "disabled"
			}
			tab = append(tab, obj.NewUser(u.Id, ident, "", u.Name, u.Email, roles))
		}

	} else {
		tools.Debug("Recherche utilisateur nextcloud %d", resp.StatusCode())
		return nil
	}
	return tab
}

func (de *DestNextCloud) CreateUser(user *obj.User) error {

	var result struct {
		Ocs struct {
			Data struct {
				Id string `json:"id"`
			} `json:"data"`
		} `json:"ocs"`
	}
	resp, err := de.mbt.R().
		SetBody(map[string]any{
			"userid":      user.Identifiant,
			"displayName": user.NomComplet,
			"email":       user.AdresseMail,
			"password":    "",
		}).
		SetResult(&result).
		Post(de.api + "cloud/users")

	if err != nil {
		tools.Error("Création utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 201 {
		tools.Error("Création utilisateur nextcloud %s", resp.String())
	}
	user.Uid = result.Ocs.Data.Id
	return nil
}

func (de *DestNextCloud) UpdateUser(user *obj.User) error {

	resp, err := de.mbt.R().
		SetPathParam("ident", user.Identifiant).
		SetBody(map[string]any{
			"displayName": user.NomComplet,
			"email":       user.AdresseMail,
		}).
		Patch(de.api + "cloud/users/{ident}")

	if err != nil {
		tools.Error("Mise à jour utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 200 {
		tools.Error("Mise à jour utilisateur nextcloud %s", resp.String())
	}
	if strings.Contains(user.Roles, "disabled") {
		resp, err = de.mbt.R().
			SetPathParam("ident", user.Identifiant).
			Put(de.api + "cloud/users/{ident}/enable")
		if err != nil {
			tools.Error("Mise à jour utilisateur nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 {
			tools.Error("Mise à jour utilisateur nextcloud %s", resp.String())
		}
		user.Roles = strings.Replace(user.Roles, "disabled", "", 1)
	}
	return nil

}

func (de *DestNextCloud) DeleteUser(user *obj.User) error {

	resp, err := de.mbt.R().
		SetPathParam("uid", user.Uid).
		Delete(de.api + "/users/{uid}") // /ocs/v2.php/cloud/users/{userId}

	if err != nil {
		tools.Error("Suppression utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 204 {
		tools.Error("Suppression utilisateur nextcloud %s", resp.String())
	}
	return nil
}

// nextcloud role methodes

func (de *DestNextCloud) GetRole(prj *obj.Project, user *obj.User) string {

	var result struct {
		Users []struct {
			Name  string `json:"name"`
			Level struct {
				Name string `json:"name"`
			} `json:"access_level"`
		} `json:"users"`
	}
	resp, err := de.mbt.R().
		SetPathParam("pid", prj.Pid).
		SetResult(&result).
		Get(de.api + "/projects/{pid}/users")

	if err != nil {
		tools.Error("Role utilisateur nextcloud %v", err)
		return ""
	}
	if resp.StatusCode() != 200 {
		tools.Error("Role utilisateur nextcloud %s", resp.String())
		return ""
	}
	// Recherche cet utilisateur
	for _, r := range result.Users {
		if r.Name == user.Identifiant {
			return r.Level.Name
		}
	}
	return ""
}

func (de *DestNextCloud) CreateRole(prj *obj.Project, user *obj.User, role string) error {

	//id, _ := strconv.Atoi(user.Uid)
	resp, err := de.mbt.R().
		SetPathParam("pid", prj.Pid).
		SetBody(map[string]any{
			"user":         map[string]string{"name": user.Identifiant},
			"access_level": map[string]string{"name": role},
		}).
		Put(de.api + "/projects/{pid}/users")

	if err != nil {
		tools.Error("Création/Mise à jour Role utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 204 {
		tools.Error("Création/Mise à jour Role utilisateur nextcloud %s", resp.String())
	}
	return nil
}

func (de *DestNextCloud) UpdateRole(prj *obj.Project, user *obj.User, role string) error {
	return de.CreateRole(prj, user, role)
}

func (de *DestNextCloud) DeleteRole(prj *obj.Project, user *obj.User) error {
	resp, err := de.mbt.R().
		SetPathParams(map[string]string{
			"pid": prj.Pid,
			"uid": user.Uid,
		}).
		SetBody(map[string]any{
			"user": map[string]string{"name": user.Identifiant},
		}).
		Delete(de.api + "/projects/{pid}/users/{uid}")

	if err != nil {
		tools.Error("Suppression Role utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 204 {
		tools.Error("Suppression Role utilisateur nextcloud %s", resp.String())
	}
	return nil
}
