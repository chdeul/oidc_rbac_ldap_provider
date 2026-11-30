package projet

import (
	obj "main/objets"
	"main/projet/destinat"
	"main/projet/referent"
	"main/tools"
	"strings"
)

func LectureProjet(users []obj.Right) {

	// catch exception
	tools.Recover()

	// Droits lus dans un .csv
	header := users[0]

	// Referentiel d'utilisateur indiqué
	ref := referent.RefFactory()
	defer referent.RefClose(ref)

	// Destinataires de droits sur projet
	dest := destinat.DestFactories(header.Tools)
	defer destinat.DestCloseAll(dest)

	// Projet dans chaque outil destination
	projet := searchProjects(header.Type, dest)
	if tools.Check(projet) {

		// Sauvegarde locale du projet.csv pour batch et ihm
		StoreCsvProject(users)
	}
	// Pour chaque utilisateur ou groupe déclaré (sauf entete)
	ud := users[1:]
	for _, up := range ud {

		// traitement
		switch up.Type {

		case "User": // Declare les users et leurs roles

			// Verifier syntaxe des identifiants
			if !tools.IsIdent(up.Name) {

				// TODO  notifier ( email qui?   logs : comment où ?)

				tools.Error("Identifiant Utilisateur incorrect : %s", up.Name)
				continue
			}

			// Recherche l'utilisateur dans le référentiel
			urs := ref.SearchUser(up.Name)

			// non trouvé ou non unique
			if len(urs) != 1 {
				uniq := ""
				if len(urs) > 1 {
					uniq = "non-unique"
				}
				tools.Error("Utilisateur non trouvé dans l'annuaire : %s %s", up.Name, uniq)
				continue
			}
			// Trouvé
			user := urs[0]

			// add role if
			if referent.IntoEmails(ref, user, "external") {
				user.Roles += ",external"
			}

			// Propage le rbac dans les outils
			updateRights(projet, user, dest, up.Tools)

		case "Group": // Déclare les groupes et leurs roles

			// Verifier syntaxe des noms de groupe
			if !tools.IsGroup(up.Name) {
				tools.Error("Identifiant Groupe incorrect : %s", up.Name)
				continue
			}

			// Groupe constitués sur filtrage email référentiel  !@internal.com, @societe.com
			urs := referent.SearchEmails(ref, up.Name)

			// Sinon groupe de role: name
			if urs == nil {
				// Recherche des utilisateurs de ce groupe dans le référentiel
				urs = ref.SearchGroup(up.Name)
			}
			// Aucun trouvé
			if len(urs) == 0 {
				tools.Warn("Groupe vide dans l'annuaire : %s", up.Name)
				continue
			}
			// Chaque user du groupe
			for _, user := range urs {

				// add role if
				if referent.IntoEmails(ref, user, "external") {
					user.Roles += ",external"
				}

				// Propage le rbac dans les outils
				updateRights(projet, user, dest, up.Tools)
			}

		default:
			tools.Error("Type dans projet inconnu %s", up.Type)
		}
	}
	// 2eme passe : Pour chaque outil destination
	for i, d := range dest {

		// Projet dans l'outil
		if projet[i] == nil {
			continue
		}
		// Suppression ou Notification de droits non listés dans le projet
		removeRights(d, projet[i], ud)
	}
	// Note: Suppression utilisateur : par batch
}

// Recherche le projet de nom donné dans chaque outil
func searchProjects(prjname string, dest []destinat.Destination) []*obj.Project {

	// tableau des projets de chaque outil
	tab := make([]*obj.Project, len(dest))

	// Pour chaque outil destination
	for i, d := range dest {
		p := d.SearchProjects(prjname)
		if len(p) == 1 {
			tab[i] = p[0]
		} else if len(p) > 1 {
			tools.Error("multiple projets trouvés pour %s dans %s", prjname, d.Name)
		}
	}
	return tab
}

// Cree ou met à jour si besoin les roles, pour chaque destination, pour cet utilisateur
func updateRights(projet []*obj.Project, user *obj.User, dest []destinat.Destination, droit []string) {

	// Pour chaque outil destination
	for i, d := range dest {

		// Projet dans l'outil
		if projet[i] == nil {
			tools.Error("projet inexistant dans %s", d.Name())
			continue
		}

		// Droit dans outil non vide pour cet utilisateur
		if droit[i] != "" {

			// Cherche l'utilisateur dans l'outil
			var userd obj.User
			udl := d.SearchUsers(user.Identifiant)

			// Si non trouvé : le Crée
			if len(udl) == 0 {

				uid := user.Uid
				err := d.CreateUser(user)
				if tools.CheckError(err, "Create User") {
					continue
				}
				// récupéré avec l'id propre à l'outil
				userd = *user
				user.Uid = uid

			} else if len(udl) == 1 {

				// Trouvé ( avec l'id propre à l'outil )
				userd = *(udl[0])

				// Disabled -> Activer par un update
				disabled := strings.Contains(userd.Roles, "disabled")

				// et à mettre à jour si besoin   // TODO Disabled -> Activer
				if userd.AdresseMail != user.AdresseMail || userd.NomComplet != user.NomComplet || disabled {
					err := d.UpdateUser(user)
					tools.CheckError(err, "Update User mail or name")
					userd.AdresseMail = user.AdresseMail
					userd.NomComplet = user.NomComplet
				}
			} else {
				tools.Error("utilisateur multiple %s dans %s", user.Identifiant, d.Name())
				continue
			}
			// Créer ou modifier le role pour cet utilisateur et ce projet
			role := d.GetRole(projet[i], &userd)
			if droit[i] != role {
				if role == "" {
					// Créer le role pour cet utilisateur et ce projet
					d.CreateRole(projet[i], &userd, droit[i])
				} else {
					// Modifier le role pour cet utilisateur et ce projet
					// TODO  Warning si ancien role < droit[i] nouveau + cas dans group et hors
					d.UpdateRole(projet[i], &userd, droit[i])
				}
			}
		}
	}

}

// Notifie, voire supprime des droits non déclarés
func removeRights(d destinat.Destination, prj *obj.Project, users []obj.Right) {

	// Recherche tous les utilisateurs avec droits sur ce projet dans l'outil d
	ud := d.SearchUsersRole(prj)
	for _, user := range ud {

		// Pour chaque utilisateur ou groupe déclaré
		found := false
		for i, up := range users {

			if up.Type == "User" {

				// Si dans la liste et avec droit : ok, on le gère
				found = up.Name == user.Identifiant
				if found && up.Tools[i] == user.Roles {
					break
				}
				// droit updaté & déclassé : droit différent
				if found && up.Tools[i] > user.Roles {
					//   warning
				}
			}
			if up.Type == "Group" {
				// Notifie les groupes et leurs roles non listés
				// droit group	non listé
			}
		}
		if !found {
			// utilisateur/droit ajouté manuellement : suppression/ajout droit éventuel,à proposer
			// si pas dans la liste ou sans droit  : warning, voire suppression droit
			// d.DeleteRole(projet[i], user)
		}
	}

	// Notifie les users avec droits plus fort que déclarés

	// Notifie les projets avec trop de chefs de projets, administrateurs

	// Utilisateur déclarés ou non disparu de l'annuaire de ref
}
