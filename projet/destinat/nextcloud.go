package destinat

import (
	"fmt"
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

//   project = Directory(files) + Deck(tickets,kanban,gantt) +  3 shares/groups (of users)
//   users
//   roles : partage on files = read/write, read, custom()
//           partage on deck  = read, read/write, partage, gerer , 1 proprio

// 3 groups projets, 3 roles
// permissions - (bitset) 1 = read; 2 = update; 4 = create; 8 = delete; 16 = share; (31 = all )
var perms = []int{1, 7, 31}
var groups = []string{"_readers", "_writers", "_managers"}

func (de *DestNextCloud) Name() string {
	return "nextcloud"
}

func NewDestNextCloud() (*DestNextCloud, error) {

	// Charge la configuration
	cfg := tools.Cfg.Dest["nextcloud"]
	if tools.Check(cfg) {
		// cree le client d'API Rest NextCloud
		client := resty.New().SetDebug(false)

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

func (de *DestNextCloud) SearchUsersRole(prj *obj.Project) []*obj.User {

	// Table de la réponse nextcloud
	var result struct {
		Ocs struct {
			Data []struct {
				Id          string `json:"id"`
				Share       int    `json:"share_type"`
				Type        string `json:"item_type"`
				Path        string `json:"path"`
				Permissions int    `json:"item_permissions"`
				With        string `json:"share_with"`
			} `json:"data"`
		} `json:"ocs"`
	}

	// Chercher les projets : dossier à la racines
	resp, err := de.mbt.R().
		SetPathParam("projet", prj.Identifiant).
		SetResult(&result).
		Get(de.api + "ocs/v2.php/apps/files_sharing/api/v1/shares?path=/{projet}&subfiles=false")
	if err != nil {
		tools.Error("Recherche projet nextcloud %v", err)
		return nil
	}
	// Match en Table rendue
	var tab []*obj.User
	if resp.StatusCode() == 200 { // Search ok
		for _, p := range result.Ocs.Data {

			//  "/projet"   partagé avec group  "projet"
			nom := p.Path[1:]
			if nom == prj.Identifiant && p.Type == "folder" {
				// Group of users
				if p.Share == 1 {
					tu := searchGroup(de, p.With)
					tab = append(tab, tu...)
				}
				// User
				if p.Share == 2 {
					u := de.SearchUser(p.With)
					u.Roles = getRoleString(p.Permissions)
					tab = append(tab, u)
				}
			}
		}
	}
	return tab
}

func (de *DestNextCloud) SearchProject(projet string) *obj.Project {

	// Table de la réponse nextcloud
	var result struct {
		Ocs struct {
			Data []struct {
				Id          string `json:"id"`
				Share       int    `json:"share_type"`
				Type        string `json:"item_type"`
				Path        string `json:"path"`
				Permissions int    `json:"item_permissions"`
				With        string `json:"share_with"`
			} `json:"data"`
		} `json:"ocs"`
	}

	// Chercher les projets : dossier à la racines
	resp, err := de.mbt.R().
		SetPathParam("projet", projet).
		SetResult(&result).
		Get(de.api + "ocs/v2.php/apps/files_sharing/api/v1/shares?path=/{projet}&subfiles=false")
	if err != nil {
		tools.Error("Recherche projet nextcloud %v", err)
		return nil
	}
	// Convertit en Projet
	pids := ""
	var prj *obj.Project
	if resp.StatusCode() == 200 { // Search ok
		for _, p := range result.Ocs.Data {

			//  "/projet"   partagé avec group  "projet_readers"
			nom := p.Path[1:]
			if nom == projet && p.Type == "folder" && p.Share == 1 && (nom+groups[0]) == p.With {

				// Lire le fichier description projet
				resp, err = de.mbt.R().
					SetPathParam("path", "/"+nom+"/description.txt").
					SetHeader("X-Requested-With", "XMLHttpRequest").
					SetHeader("OCS-APIRequest", "false").
					SetHeader("Accept", "text/xml, application/xml").
					Get(de.api + "remote.php/dav/files/admin/{path}")
				if err != nil {
					tools.Error("Search project desc nextcloud %v", err)
				} else if resp.StatusCode() != 200 { // ok
					tools.Error("Search project desc nextcloud failed http %d", resp.StatusCode())
				}
				prj = obj.NewProject(p.Id, nom, nom, resp.String(), "private")
			}
			if nom == projet && p.Type == "folder" && p.Share == 3 { // public share
				pids = ",ps=" + p.Id
			}
		}
	} else {
		tools.Error("Recherche projet nextcloud %s", resp.String())
		return nil
	}
	// Public ou privé selon  shareid public existe
	if pids == "" {
		prj.Visibilite = "private"
	} else {
		prj.Visibilite = "public"
	}
	/*
		// Chercher les groupes id
		for _, role := range groups {
			resp, err = de.mbt.R().
				SetPathParam("group", prj.Identifiant+role).
				// SetResult(&result).
				Get(de.api + "ocs/v1.php/cloud/groups/{group}")
			if err != nil {
				tools.Error("Search project group nextcloud %v", err)
				return nil
			}
			if resp.StatusCode() != 200 { // ok
				tools.Error("Search project group nextcloud failed http %d", resp.StatusCode())
				return nil
			}

		}
	*/
	// Chercher les pid du Deck et ses acl
	var dresult []struct {
		Id      int    `json:"id"`
		Title   string `json:"title"`
		TimeDel int    `json:"deletedAt"`
		Acl     []struct {
			Id int `json:"id"`
		} `json:"acl"`
	}
	resp, err = de.mbt.R().
		SetResult(&dresult).
		Get(de.api + "index.php/apps/deck/api/v1.1/boards")
	if err != nil {
		tools.Error("Search project deck nextcloud %v", err)
		return nil
	}
	if resp.StatusCode() != 200 { // ok
		tools.Error("Search project deck nextcloud failed http %d", resp.StatusCode())
		return nil
	}
	for _, d := range dresult {
		// Attention : board non réellement supprimé immédiatement ( Timedel != 0 )
		if d.Title == projet && d.TimeDel == 0 {
			pids = pids + ",bd=" + strconv.Itoa(d.Id)
			for j, a := range d.Acl {
				pids = pids + ",acl" + strconv.Itoa(j) + "=" + strconv.Itoa(a.Id)
			}
			break
		}
	}
	// Retourne le projet et ses pids associés
	prj.Pid = pids
	return prj
}

func (de *DestNextCloud) CreateProject(prj *obj.Project) error {

	var result struct {
		Id int `json:"id"`
	}
	/* Create :
	Dossier /projet   partagé avec 3 groupes : projet , projet_writers , projet_managers
	  sur option: Deck ( kanban, gantt, tickets )  partagé avec les 3 groupes
	*/
	// Créer un dossier projet à la racine
	resp, err := de.mbt.R().
		SetPathParam("project", "/"+prj.Identifiant).
		SetHeader("X-Requested-With", "XMLHttpRequest").
		SetHeader("OCS-APIRequest", "false").
		SetHeader("Accept", "text/xml, application/xml").
		Execute("MKCOL", de.api+"remote.php/dav/files/admin/{project}")
	if err != nil {
		tools.Error("Create project folder nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 201 { // created
		tools.Error("Create project folder nextcloud failed http %d", resp.StatusCode())
		return fmt.Errorf("not created")
	}

	// Créer un fichier description projet
	resp, err = de.mbt.R().
		SetPathParam("path", "/"+prj.Identifiant+"/description.txt").
		SetBody(prj.Description).
		SetHeader("X-Requested-With", "XMLHttpRequest").
		SetHeader("OCS-APIRequest", "false").
		SetHeader("Accept", "text/xml, application/xml").
		Put(de.api + "remote.php/dav/files/admin/{path}")
	if err != nil {
		tools.Error("Create project desc nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 201 { // created
		tools.Error("Create project desc nextcloud failed http %d", resp.StatusCode())
		return fmt.Errorf("not created")
	}

	// Créer 3 groupes du projets
	for i, role := range groups {

		resp, err = de.mbt.R().
			SetBody(map[string]any{"groupid": prj.Identifiant + role}).
			SetResult(&result).
			Post(de.api + "ocs/v1.php/cloud/groups")
		if err != nil {
			tools.Error("Create project group nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // ok
			tools.Error("Create project group nextcloud failed http %d", resp.StatusCode())
			return fmt.Errorf("not created")
		}
		// Memorise le group id
		// is := strconv.Itoa(i)
		// pids = pids + ",gr" + is + "=" + strconv.Itoa(result.Id)

		// Et les partage de type group associé  1  7 ou 31
		resp, err = de.mbt.R().
			SetBody(map[string]any{
				"path":        "/" + prj.Identifiant,  // folder path
				"shareType":   1,                      // group
				"shareWith":   prj.Identifiant + role, // groupid
				"permissions": perms[i],               // bitset
			}).
			SetResult(&result).
			Post(de.api + "ocs/v2.php/apps/files_sharing/api/v1/shares")
		if err != nil {
			tools.Error("Create project role nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // created
			tools.Error("Create project role nextcloud failed http %d", resp.StatusCode())
			return fmt.Errorf("not created")
		}
		// Memorise le group share  id
		// pids = pids + ",gs" + is + "=" + strconv.Itoa(result.Id)
	}

	pids := ""
	if prj.Visibilite != "private" {

		// Et les partage externe
		resp, err = de.mbt.R().
			SetBody(map[string]any{
				"path":      "/" + prj.Identifiant, // folder path
				"shareType": 3,                     // lien lecture public
			}).
			SetResult(&result).
			Post(de.api + "ocs/v2.php/apps/files_sharing/api/v1/shares")
		if err != nil {
			tools.Error("Create project public nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // created
			tools.Error("Create project public nextcloud failed http %d", resp.StatusCode())
			return fmt.Errorf("not created")
		}
		// Memorise le puclic share id
		pids = pids + ",ps=" + strconv.Itoa(result.Id)
	}

	// Créer Deck sur option
	resp, err = de.mbt.R().
		SetBody(map[string]any{
			"title": prj.Identifiant,
			"color": "808080",
		}).
		SetResult(&result).
		Post(de.api + "index.php/apps/deck/api/v1.1/boards")
	if err != nil {
		tools.Error("Create project deck nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 200 { // created
		tools.Error("Create project deck nextcloud failed http %d", resp.StatusCode())
		return fmt.Errorf("not created")
	}
	// Memorise le board id
	boardId := strconv.Itoa(result.Id)
	pids = pids + ",bd=" + boardId
	for i, role := range groups {
		// Et les partage de type group associés
		resp, err = de.mbt.R().
			SetPathParam("boardId", boardId).
			SetBody(map[string]any{
				"type":             1,                      // group
				"participant":      prj.Identifiant + role, // groupid
				"permissionEdit":   i >= 1,
				"permissionShare":  i == 2,
				"permissionManage": i == 2,
			}).
			SetResult(&result).
			Post(de.api + "index.php/apps/deck/api/v1.0/boards/{boardId}/acl")
		if err != nil {
			tools.Error("Create project deck role nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // created
			tools.Error("Create project deck role nextcloud failed http %d", resp.StatusCode())
			return fmt.Errorf("not created")
		}
		// Memorise le acl share id
		//is := strconv.Itoa(i)
		//pids = pids + ",ds" + is + "=" + strconv.Itoa(result.Id)
	}
	prj.Pid = pids
	return nil
}

func (de *DestNextCloud) UpdateProject(prj *obj.Project) error {

	var result struct {
		Id int `json:"id"`
	}
	// Update fichier description projet
	resp, err := de.mbt.R().
		SetPathParam("path", "/"+prj.Identifiant+"/description.txt").
		SetBody(prj.Description).
		SetHeader("X-Requested-With", "XMLHttpRequest").
		SetHeader("OCS-APIRequest", "false").
		SetHeader("Accept", "text/xml, application/xml").
		Put(de.api + "remote.php/dav/files/admin/{path}")
	if err != nil {
		tools.Error("Create project desc nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 204 { // no content
		tools.Error("Create project desc nextcloud failed http %d", resp.StatusCode())
		return fmt.Errorf("not created")
	}
	// Recherche shareid public
	psi := getId(prj.Pid, "ps")

	// update public / private
	if prj.Visibilite != "private" && psi == "" {

		// Changement private -> Public
		resp, err = de.mbt.R().
			SetBody(map[string]any{
				"path":      "/" + prj.Identifiant, // folder path
				"shareType": 3,                     // lien lecture public
			}).
			SetResult(&result).
			Post(de.api + "ocs/v2.php/apps/files_sharing/api/v1/shares")
		if err != nil {
			tools.Error("Update project public nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // ok
			tools.Error("Update project public nextcloud failed http %d", resp.StatusCode())
			return fmt.Errorf("not updated")
		}
		// Ajoute le public shareid créé
		prj.Pid = prj.Pid + ",ps=" + strconv.Itoa(result.Id)

	} else if prj.Visibilite == "private" && psi != "" {

		// Changement public -> private
		resp, err = de.mbt.R().
			SetPathParam("shareid", psi).
			Delete(de.api + "ocs/v2.php/apps/files_sharing/api/v1/shares/{shareid}")
		if err != nil {
			tools.Error("Update project public nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // ok
			tools.Error("Update project public nextcloud failed http %d", resp.StatusCode())
			return fmt.Errorf("not created")
		}
		// Retire le public shareid supprimé
		prj.Pid = strings.Replace(prj.Pid, ",ps="+psi, "", 1)
	}
	// Desk : nothing
	return nil
}

func (de *DestNextCloud) DeleteProject(prj *obj.Project) error {

	// Supprimer les acl du deck (boardid)
	bd := getId(prj.Pid, "bd")
	for j := range 3 {
		acl := getId(prj.Pid, "acl"+strconv.Itoa(j))
		if acl != "" {
			// Supprimer le Deck sur option
			resp, err := de.mbt.R().
				SetPathParam("boardId", bd).
				SetPathParam("aclId", acl).
				Delete(de.api + "index.php/apps/deck/api/v1.1/boards/{boardId}/acl/{aclId}")

			if err != nil {
				tools.Error("Delete project deck acl nextcloud %v", err)
				return err
			}
			if resp.StatusCode() != 200 { // ok
				tools.Error("Delete project deck acl nextcloud failed http %d", resp.StatusCode())
				return fmt.Errorf("not deleted")
			}
		}
	}

	// Supprimer le Deck sur option
	resp, err := de.mbt.R().
		SetPathParam("boardId", bd).
		Delete(de.api + "index.php/apps/deck/api/v1.1/boards/{boardId}")

	if err != nil {
		tools.Error("Delete project deck nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 200 { // ok
		tools.Error("Delete project deck nextcloud failed http %d", resp.StatusCode())
		return fmt.Errorf("not deleted")
	}
	// Supprimer un dossier projet à la racine
	resp, err = de.mbt.R().
		SetPathParam("project", prj.Identifiant).
		SetHeader("X-Requested-With", "XMLHttpRequest").
		SetHeader("OCS-APIRequest", "false").
		SetHeader("Accept", "text/xml, application/xml").
		Delete(de.api + "remote.php/dav/files/admin/{project}")

	if err != nil {
		tools.Error("Delete project nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 204 { // no content
		tools.Error("Delete project nextcloud failed http %d", resp.StatusCode())
		return fmt.Errorf("not deleted")
	}

	// Auto deleted
	// Syntax: /ocs/v2.php/apps/files_sharing/api/v1/shares/<share_id>
	// Method: DELETE

	// Supprimer les 3 groupes
	for _, role := range groups {
		// gr := getId(prj.Pid, "gr"+strconv.Itoa(i))
		resp, err = de.mbt.R().
			SetPathParam("group", prj.Identifiant+role).
			Delete(de.api + "ocs/v1.php/cloud/groups/{group}")

		if err != nil {
			tools.Error("Delete project group nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // ok
			tools.Error("Delete project group nextcloud failed http %d", resp.StatusCode())
			return fmt.Errorf("not deleted")
		}
	}
	return nil
}

// nextcloud users methodes

func (de *DestNextCloud) SearchUser(ident string) *obj.User {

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
		Get(de.api + "ocs/v2.php/cloud/users/details?search={name}") // &enabled=true et false

	if err != nil {
		tools.Error("Recherche utilisateur nextcloud %v", err)
		return nil
	}

	// Conversion
	var user *obj.User
	if resp.StatusCode() == 200 { // Search ok
		for ident, u := range result.Ocs.Data.Users {
			// disabled si inactif
			roles := ""
			if !u.Enabled {
				roles = "disabled"
			}
			if user != nil {
				return nil
			}
			user = obj.NewUser(u.Id, ident, "", u.Name, u.Email, roles)
		}
	} else {
		tools.Debug("Recherche utilisateur nextcloud %d", resp.StatusCode())
		return nil
	}
	return user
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
		Post(de.api + "ocs/v2.php/cloud/users")

	if err != nil {
		tools.Error("Création utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 200 {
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
		Patch(de.api + "ocs/v2.php/cloud/users/{ident}")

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
		Delete(de.api + "ocs/v2.php/cloud/users/{uid}")

	if err != nil {
		tools.Error("Suppression utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 200 {
		tools.Error("Suppression utilisateur nextcloud %s", resp.String())
	}
	return nil
}

// nextcloud role methodes

func (de *DestNextCloud) GetRole(prj *obj.Project, user *obj.User) string {

	grole := ""
	for _, role := range groups {

		var result struct {
			Ocs struct {
				Data struct {
					Users []string `json:"users"`
				} `json:"data"`
			} `json:"ocs"`
		}
		// Recherche dans ce role
		resp, err := de.mbt.R().
			SetPathParam("group", prj.Identifiant+role).
			SetResult(&result).
			Get(de.api + "ocs/v1.php/cloud/groups/{group}")

		if err != nil {
			tools.Error("Get role utilisateur nextcloud %v", err)
			return ""
		}
		if resp.StatusCode() != 200 {
			tools.Error("Get role utilisateur nextcloud %s", resp.String())
		}
		// Si l'utilisateur y est
		for _, u := range result.Ocs.Data.Users {
			if u == user.Identifiant {
				grole = role[1 : len(role)-1]
				break
			}
		}
	}
	return grole
}

func (de *DestNextCloud) CreateRole(prj *obj.Project, user *obj.User, role string) error {

	// Retire des groupes
	e := de.DeleteRole(prj, user)
	if e != nil {
		return e
	}

	// Ajouter l'utilisateur au group de ce role
	resp, err := de.mbt.R().
		SetPathParam("ident", user.Uid).
		SetBody(map[string]any{"groupid": prj.Identifiant + "_" + role + "s"}).
		Post(de.api + "ocs/v1.php/cloud/users/{ident}/groups")

	if err != nil {
		tools.Error("Create role utilisateur nextcloud %v", err)
		return err
	}
	if resp.StatusCode() != 200 {
		tools.Error("Create role utilisateur nextcloud %s", resp.String())
		return fmt.Errorf("create error")
	}
	user.Roles = role
	return nil
}

func (de *DestNextCloud) UpdateRole(prj *obj.Project, user *obj.User, role string) error {
	return de.CreateRole(prj, user, role)
}

func (de *DestNextCloud) DeleteRole(prj *obj.Project, user *obj.User) error {

	// Retire l'utilisateur des groupes
	for _, role := range groups {
		resp, err := de.mbt.R().
			SetPathParam("ident", user.Uid).
			SetQueryParam("groupid", prj.Identifiant+role).
			Delete(de.api + "ocs/v1.php/cloud/users/{ident}/groups")

		if err != nil {
			tools.Error("Delete role utilisateur nextcloud %v", err)
			return err
		}
		if resp.StatusCode() != 200 {
			tools.Error("Delete role utilisateur nextcloud %s", resp.String())
			return fmt.Errorf("delete error")
		}
	}
	user.Roles = ""
	return nil
}

// Recherche un id dans pid
func getId(pid, prefix string) string {

	pids := strings.Split(pid, ",")
	for _, p := range pids {
		pi := strings.Split(p, "=")
		if len(pi) == 2 && pi[0] == prefix {
			return pi[1]
		}
	}
	return ""
}

func getRoleString(perm int) string {

	switch perm {
	case 1:
		return "reader"
	case 7:
		return "writer"
	case 31:
		return "manager"
	default: // Custom perms , near writer perms
		return "writer"
	}
	// 1 = read; 2 = update; 4 = create; 8 = delete; 16 = share; 31 = all
}

func searchGroup(de *DestNextCloud, name string) []*obj.User {

	var result struct {
		Ocs struct {
			Data struct {
				Users []string `json:"users"`
			} `json:"data"`
		} `json:"ocs"`
	}
	resp, err := de.mbt.R().
		SetPathParam("groupid", name).
		SetResult(&result).
		Get(de.api + "ocs/v1.php/cloud/groups/{groupid}")
	if err != nil {
		tools.Error("Search project group nextcloud %v", err)
		return nil
	}
	if resp.StatusCode() != 200 { // ok
		tools.Error("Search project group nextcloud failed http %d", resp.StatusCode())
		return nil
	}
	role := getRoleGroup(name)
	tab := []*obj.User{}
	for _, u := range result.Ocs.Data.Users {
		user := de.SearchUser(u)
		if user != nil {
			user.Roles = role
			tab = append(tab, user)
		}
	}
	return tab
}

func getRoleGroup(name string) string {
	for _, role := range groups {
		if strings.HasSuffix(name, role) {
			return role[1 : len(role)-1]
		}
	}
	return ""
}
