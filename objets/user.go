package obj

type User struct {
	Uid         string // Numéro (uid) propre à chaque outil ou idem identifiant
	Identifiant string // Nom court (sn) : champ "Clé" de la table
	MotDePasse  string // Crypté (userPassword) si possible  ou vide
	AdresseMail string // Adresse mail (mail) pas forcément unique
	NomComplet  string // Nom (cn) split(Prénom Nom)
	Roles       string // Roles (title), Services, divers  ex:  Manager,Security, propre à chaque outil
}

func NewUser(id, ident, mdp, nom, mail, roles string) *User {
	return &User{Uid: id, Identifiant: ident, MotDePasse: mdp, NomComplet: nom, AdresseMail: mail, Roles: roles}
}

func MapToUser(val any) *User {

	var obj User
	m, ok := val.(map[string]any)
	if ok {
		if v, o := m["Uid"].(string); o {
			obj.Uid = v
		}
		if v, o := m["Identifiant"].(string); o {
			obj.Identifiant = v
		}

		if v, o := m["NomComplet"].(string); o {
			obj.NomComplet = v
		}

		if v, o := m["AdresseMail"].(string); o {
			obj.AdresseMail = v
		}

		if v, o := m["Roles"].(string); o {
			obj.Roles = v
		}
		// Cas api Rest generique
		if v, o := m["Enabled"].(string); o && v == "false" {
			obj.Roles = obj.Roles + ",disabled"
		}
		// On ne remonte pas le MotDePasse éventuel
	}
	return &obj
}

func MapToUsers(val any) []*User {

	t, ok := val.([]map[string]any)
	if !ok {
		return nil
	}
	// Allocation Tableau résultat
	tab := make([]*User, len(t))
	for i, te := range t {
		tab[i] = MapToUser(te)
	}
	return tab
}
