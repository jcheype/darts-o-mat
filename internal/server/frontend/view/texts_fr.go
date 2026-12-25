package view

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// textsFR are the French texts. Whatever isn't defined here comes from textsEN.
// Spaces before : ; ? ! % and inside « » are no-break spaces, written as \u00a0.
type textsFR struct{ textsEN }

// pluralFR picks the singular for 0 and 1, as French does.
func pluralFR(n int, one, many string) string {
	if n < 2 {
		return one
	}
	return many
}

func (textsFR) Decimal(f float64) string {
	return strings.Replace(strconv.FormatFloat(f, 'f', 1, 64), ".", ",", 1)
}
func (textsFR) Percent(ratio float64) string {
	return strconv.Itoa(int(math.Round(ratio*100))) + "\u00a0%"
}

func (textsFR) NavStats() string    { return "Statistiques" }
func (textsFR) NavFriends() string  { return "Amis" }
func (textsFR) NavBoards() string   { return "Cibles" }
func (textsFR) NavSettings() string { return "Paramètres" }
func (textsFR) AccentColor() string { return "Couleur d’accent" }
func (textsFR) AccentColorHint() string {
	return "Ta couleur sur la page de jeu, par exemple comme cadre de la carte quand c’est ton tour. Sans choix, elle dépend de ton nom."
}
func (textsFR) ColorAuto() string { return "D’après mon nom" }
func (textsFR) ColorName(color string) string {
	if name, ok := map[string]string{"green": "Vert", "red": "Rouge", "sky": "Bleu ciel", "violet": "Violet", "pink": "Rose", "orange": "Orange"}[color]; ok {
		return name
	}
	return color
}
func (textsFR) Logout() string        { return "Se déconnecter" }
func (textsFR) Language() string      { return "Langue" }
func (textsFR) SoundOn() string       { return "🔊 Son activé" }
func (textsFR) SoundOff() string      { return "🔇 Son coupé" }
func (textsFR) SoundBlocked() string  { return "🔈 Clique pour le son" }
func (textsFR) FullscreenOn() string  { return "⛶ Plein écran" }
func (textsFR) FullscreenOff() string { return "⛶ Quitter le plein écran" }

func (textsFR) AroundTheClock() string { return "Tour de l’horloge" }
func (textsFR) FreeThrow() string      { return "Lancer libre" }
func (textsFR) WithBull() string       { return " avec bull" }
func (textsFR) MultiplierSkips() string {
	return ", sauts avec double/triple"
}
func (textsFR) FirstToSets(sets, legs int) string {
	return "Premier à " + strconv.Itoa(sets) + " sets de " + strconv.Itoa(legs) + " " + pluralFR(legs, "manche", "manches")
}

func (textsFR) ToTournament() string  { return "Vers le tournoi" }
func (textsFR) Rematch() string       { return "Revanche" }
func (textsFR) ToRematch() string     { return "Vers la revanche" }
func (textsFR) BullOff() string       { return "Tir au bull" }
func (textsFR) LegN(n int) string     { return "Manche " + strconv.Itoa(n) }
func (textsFR) RoundN(n int) string   { return "Tour " + strconv.Itoa(n) }
func (textsFR) InvitedToGame() string { return "Tu es invité à cette partie." }
func (textsFR) Accept() string        { return "Accepter" }
func (textsFR) Decline() string       { return "Refuser" }
func (textsFR) GuestMark() string     { return "(invité)" }
func (textsFR) Accepted() string      { return "accepté" }
func (textsFR) Invited() string       { return "invité" }
func (textsFR) Uninvite() string      { return "Retirer" }
func (textsFR) AbortGame() string     { return "Annuler la partie" }
func (textsFR) EndGame() string       { return "Terminer" }
func (textsFR) EndGameConfirm() string {
	return "Terminer le lancer libre\u00a0? Tes fléchettes restent dans ta carte de chaleur."
}
func (textsFR) GameEnded() string   { return "Lancer libre terminé" }
func (textsFR) StatusEnded() string { return "terminé" }
func (textsFR) BoardInUse() string  { return "occupée, l’autre partie la perd" }
func (textsFR) LandingLead() string {
	return "Un compteur de fléchettes libre et open source que tu héberges toi-même. Saisis tes lancers ou laisse des caméras les détecter – le programme compte les points pour toi."
}

func (textsFR) LandingFeatureTitle(i int) string {
	return [...]string{"Auto-hébergé", "Libre et open source", "Comptage automatique", "Jouer ensemble"}[i%4]
}

func (textsFR) LandingFeatureText(i int) string {
	return [...]string{
		"Un seul programme ou un seul conteneur, avec SQLite pour le salon ou PostgreSQL pour plus. Tes parties et tes données restent chez toi.",
		"Sous licence AGPL-3.0. Pas d’abonnement, pas de compte chez un service tiers.",
		"darts-o-cam détecte les fléchettes avec des caméras bon marché placées près de la cible et les saisit dans la partie en cours.",
		"X01, Tour de l’horloge, Cricket et entraînement par segments, manches et sets, tournois à élimination directe et tous contre tous, amis, invités, bots pour s’entraîner et statistiques.",
	}[i%4]
}

func (textsFR) ProjectPage() string { return "Téléchargements" }
func (textsFR) ProjectPageHint() string {
	return "La page du projet propose darts-o-cam pour l’ordinateur avec les caméras, le serveur et les instructions."
}
func (textsFR) About() string { return "À propos de darts-o-mat" }

func (textsFR) Imprint() string { return "Mentions légales" }
func (textsFR) Privacy() string { return "Politique de confidentialité" }
func (textsFR) PageHint() string {
	return "Texte brut, les sauts de ligne sont conservés. Le pied de page de chaque page y renvoie, y compris pour les visiteurs non connectés\u00a0; sans texte, la page indique qu’il n’y en a pas encore."
}
func (textsFR) NoImprint() string { return "Ce serveur n’a pas encore de mentions légales." }
func (textsFR) NoPrivacy() string {
	return "Ce serveur n’a pas encore de politique de confidentialité."
}
func (textsFR) SavePage() string { return "Enregistrer" }
func (textsFR) ShowPage() string { return "Voir la page" }
func (textsFR) Saved() string    { return "Enregistré." }
func (textsFR) ErrPageTooLong(max int) string {
	return "Le texte est trop long, " + strconv.Itoa(max) + " caractères au maximum."
}
func (textsFR) AdminHint() string {
	return "Réglages de ce serveur pour tous ceux qui l’utilisent. Le premier compte inscrit est admin\u00a0; les admins peuvent nommer d’autres comptes admins."
}
func (textsFR) AdminLinkHint() string {
	return "Tu es admin de ce serveur\u00a0: tu ouvres et fermes les inscriptions, rédiges les mentions légales et la politique de confidentialité et désignes les autres admins."
}
func (textsFR) OpenAdmin() string         { return "Ouvrir l’administration" }
func (textsFR) RegistrationTitle() string { return "Inscription" }
func (textsFR) RegistrationIsOpen() string {
	return "Les inscriptions sont ouvertes\u00a0: toute personne qui atteint ce serveur peut créer un compte."
}
func (textsFR) RegistrationIsClosed() string {
	return "Les inscriptions sont fermées\u00a0: personne ne peut créer de nouveau compte."
}
func (textsFR) SiteStatsTitle() string { return "Statistiques" }
func (textsFR) SiteStatsHint(days int) string {
	return "Comptées à partir de ce que ce serveur enregistre. Les parties comptent une fois terminées. Les fléchettes comptent dans les parties commencées ces " + strconv.Itoa(days) + " derniers jours, y compris celles en cours et annulées."
}
func (textsFR) ActiveAccounts(days int) string {
	return "Comptes actifs ces " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) NewAccounts(days int) string {
	return "Nouveaux comptes ces " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) DisabledAccounts() string { return "Comptes désactivés" }
func (textsFR) CameraBoards() string     { return "Cibles avec caméra" }
func (textsFR) UsedBoards(days int) string {
	return "Cibles utilisées ces " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) RunningGames() string { return "Parties en cours" }
func (textsFR) CompletedGames(days int) string {
	return "Parties terminées ces " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) AbortedGames() string                { return "Parties annulées" }
func (textsFR) CompletedOfMode(mode string) string  { return "Parties terminées\u00a0: " + mode }
func (textsFR) RunningCompletedTournaments() string { return "Tournois en cours / terminés" }
func (textsFR) CameraDarts() string                 { return "Dont détectées par une caméra" }
func (textsFR) RecentDarts(days int) string {
	return "Fléchettes, " + strconv.Itoa(days) + " jours"
}
func (textsFR) AccountsTitle() string { return "Comptes" }
func (textsFR) AccountsHint(limit int) string {
	return "Les " + strconv.Itoa(limit) + " comptes les plus récents\u00a0; la recherche trouve les autres par nom d’utilisateur ou e-mail. Un compte désactivé ne peut plus se connecter, ses parties et ses cibles restent. Les admins ne peuvent ici être ni désactivés ni supprimés\u00a0: retire-leur d’abord le rôle."
}
func (textsFR) SearchAccounts() string { return "Nom d’utilisateur ou e-mail" }
func (textsFR) Search() string         { return "Rechercher" }
func (textsFR) MoreAccounts(limit int) string {
	return "Seuls les " + strconv.Itoa(limit) + " premiers sont affichés\u00a0; affine ta recherche pour trouver les autres."
}
func (textsFR) NoAccounts() string            { return "Aucun compte trouvé." }
func (textsFR) Registered(date string) string { return "inscrit le " + date }
func (textsFR) LastSeen(date string) string   { return "dernière activité le " + date }
func (textsFR) NeverSeen() string             { return "jamais actif" }
func (textsFR) DisabledBadge() string         { return "Désactivé" }
func (textsFR) DisableAccount() string        { return "Désactiver" }
func (textsFR) EnableAccount() string         { return "Activer" }
func (textsFR) DeleteOtherAccountConfirm(username string) string {
	return "Supprimer le compte «\u00a0" + username + "\u00a0»\u00a0? Il quitte ses parties en cours\u00a0; son joueur apparaît comme «\u00a0Joueur supprimé\u00a0» dans les parties qui restent. Cette action est irréversible."
}
func (textsFR) ErrAdminAccount() string {
	return "Les admins ne peuvent ici être ni désactivés ni supprimés. Retire d’abord le rôle d’admin."
}
func (textsFR) ErrAccountDisabled() string {
	return "Ce compte est désactivé. Adresse-toi à l’admin de ce serveur."
}
func (textsFR) Date(t time.Time) string { return t.Local().Format("02/01/2006") }
func (textsFR) CaptchaOn() string {
	return "Pour s’inscrire, il faut passer la vérification que le visiteur est une personne (Cloudflare Turnstile)."
}
func (textsFR) CaptchaTurnedOff() string {
	return "Cloudflare Turnstile est configuré mais désactivé\u00a0: l’inscription ne vérifie pas que le visiteur est une personne."
}
func (textsFR) CaptchaOff() string {
	return "L’inscription ne vérifie pas que le visiteur est une personne\u00a0; les options de démarrage du serveur peuvent activer Cloudflare Turnstile."
}
func (textsFR) TurnCaptchaOn() string     { return "Activer la vérification" }
func (textsFR) TurnCaptchaOff() string    { return "Désactiver la vérification" }
func (textsFR) OpenRegistration() string  { return "Ouvrir les inscriptions" }
func (textsFR) CloseRegistration() string { return "Fermer les inscriptions" }
func (textsFR) AdminsHint() string {
	return "Chaque admin peut tout modifier sur cette page, nommer d’autres comptes admins et leur retirer le rôle, y compris à d’autres admins. Le dernier admin ne peut pas l’abandonner."
}
func (textsFR) MakeAdmin() string   { return "Nommer admin" }
func (textsFR) RemoveAdmin() string { return "Retirer le rôle d’admin" }
func (textsFR) RemoveAdminConfirm(username string) string {
	return "Retirer le rôle d’admin à «\u00a0" + username + "\u00a0»\u00a0?"
}

func (textsFR) OpenGames() string   { return "Parties ouvertes" }
func (textsFR) NoOpenGames() string { return "Aucune partie ne cherche de joueurs pour le moment." }
func (textsFR) PlayersOfSeats(players, seats int) string {
	return strconv.Itoa(players) + " joueurs sur " + strconv.Itoa(seats)
}
func (textsFR) FormAverage(average string) string { return "moy. " + average }
func (textsFR) FormHitRate(rate string) string    { return rate + " de réussite" }
func (textsFR) NewPlayer() string                 { return "nouveau" }
func (textsFR) JoinLobby() string                 { return "Rejoindre" }
func (textsFR) LobbiesHint() string {
	return "Parties et tournois qui cherchent des joueurs. Filtre la liste pour trouver celle qui te convient et rejoins-la\u00a0: elle démarre dès que toutes les places sont prises."
}
func (textsFR) LobbiesShown(shown, total int) string {
	return strconv.Itoa(shown) + " parties ouvertes sur " + strconv.Itoa(total)
}
func (textsFR) NoMatchingGames() string { return "Aucune partie ouverte ne correspond à ces filtres." }
func (textsFR) WaitingMinutes(n int) string {
	return "attend depuis " + strconv.Itoa(n) + " min"
}
func (textsFR) WaitingHours(n int) string { return "attend depuis " + strconv.Itoa(n) + " h" }
func (textsFR) WaitingDays(n int) string {
	return "attend depuis " + strconv.Itoa(n) + " " + pluralFR(n, "jour", "jours")
}
func (textsFR) GameMode() string       { return "Mode de jeu" }
func (textsFR) FilterAny() string      { return "Peu importe" }
func (textsFR) FilterYes() string      { return "Oui" }
func (textsFR) FilterNo() string       { return "Non" }
func (textsFR) FilterReset() string    { return "Réinitialiser les filtres" }
func (textsFR) Strangers() string      { return "Inconnus" }
func (textsFR) AllowStrangers() string { return "Laisser des inconnus rejoindre" }
func (textsFR) StrangerSeats() string  { return "Nombre total de joueurs" }
func (textsFR) StrangersHint() string {
	return "La partie apparaît dans la liste des parties ouvertes tant qu’un de ses joueurs est en ligne, et démarre dès que toutes les places sont prises. Il faut un temps par volée. Un tournoi demande au moins 3 joueurs."
}
func (textsFR) WaitingForSeats(n int) string {
	if n == 1 {
		return "En attente d’1 joueur de plus."
	}
	return "En attente de " + strconv.Itoa(n) + " joueurs de plus."
}
func (textsFR) ErrNoSeat() string { return "Il n’y a plus de place libre." }
func (textsFR) ErrOpenWithoutTurnLimit() string {
	return "Une partie pour des inconnus demande un temps par volée, afin que personne qui s’est absenté ne la bloque."
}
func (textsFR) DeletedPlayer() string { return "Joueur supprimé" }
func (textsFR) DeleteGuest() string   { return "Supprimer" }
func (textsFR) DeleteGuestConfirm(name string) string {
	return "Supprimer l’invité " + name + "\u00a0? Ses parties restent, avec lui affiché comme joueur supprimé."
}
func (textsFR) DeleteGame() string { return "Supprimer" }
func (textsFR) DeleteGameConfirm() string {
	return "Supprimer définitivement cette partie ? Ses fléchettes et ses statistiques seront effacées."
}
func (textsFR) DeleteAbortedGames(n int) string {
	return "Supprimer " + plural(n, "la partie annulée", "les "+strconv.Itoa(n)+" parties annulées")
}
func (textsFR) DeleteAbortedGamesConfirm(n int) string {
	return "Supprimer définitivement " + plural(n, "la partie annulée", "les "+strconv.Itoa(n)+" parties annulées") + "\u00a0? Leurs fléchettes disparaissent de la carte des impacts."
}
func (textsFR) ErrGuestBusy() string {
	return "Cet invité participe à une partie ou à un tournoi en cours. Termine-le ou annule-le d’abord."
}
func (textsFR) DeleteAccountTitle() string { return "Supprimer le compte" }
func (textsFR) DeleteAccountHint() string {
	return "Supprime ta connexion, tes amitiés, tes cibles et tes invités. Tes propres parties et tournois en cours sont annulés\u00a0; dans ceux des autres, tu les quittes. Les parties terminées restent pour les autres, avec toi affiché comme joueur supprimé. Cette action est irréversible."
}
func (textsFR) DeleteAccountButton() string { return "Supprimer mon compte" }
func (textsFR) DeleteAccountConfirm() string {
	return "Supprimer vraiment ton compte\u00a0? Cette action est irréversible."
}
func (textsFR) ErrWrongPassword() string    { return "Le mot de passe est incorrect." }
func (textsFR) ChangePasswordTitle() string { return "Mot de passe" }
func (textsFR) ChangePasswordHint() string {
	return "Saisis ton mot de passe actuel et un nouveau d’au moins 8 caractères. Tu restes connecté ici\u00a0; partout ailleurs, tu es déconnecté."
}
func (textsFR) CurrentPassword() string      { return "Mot de passe actuel" }
func (textsFR) NewPassword() string          { return "Nouveau mot de passe" }
func (textsFR) ChangePasswordButton() string { return "Changer le mot de passe" }
func (textsFR) PasswordChanged() string      { return "Ton mot de passe a été changé." }
func (textsFR) ErrInvalidPassword() string {
	return "Le mot de passe doit comporter de 8 à 72 caractères."
}
func (textsFR) ErrTooManyGuests(max int) string {
	return "Tu peux avoir au plus " + strconv.Itoa(max) + " invités. Supprime ceux dont tu n’as plus besoin sous «\u00a0Paramètres\u00a0»."
}
func (textsFR) ErrTooManyFriends(max int) string {
	return "Tu peux avoir au plus " + strconv.Itoa(max) + " amis, demandes envoyées comprises. Retire d’abord un ami ou annule une demande."
}
func (textsFR) ErrLastAdmin() string {
	return "Tu es le seul admin de ce serveur, tu ne peux donc ni supprimer ton compte ni abandonner le rôle d’admin\u00a0: le serveur serait sans admin. Nomme d’abord un autre compte admin sous «\u00a0Administration\u00a0»."
}
func (textsFR) LeaveGame() string { return "Quitter la partie" }
func (textsFR) LeaveGameConfirm() string {
	return "Quitter vraiment la partie\u00a0? Les autres continuent sans toi."
}
func (textsFR) PlayerLeft() string { return "parti" }
func (textsFR) YouLeft() string {
	return "Tu as quitté cette partie. Tu peux toujours la consulter."
}
func (textsFR) CamerasMissing(board string, watching, cameras int) string {
	switch watching {
	case 0:
		return "Les caméras de la cible «\u00a0" + board + "\u00a0» ne détectent pas les fléchettes\u00a0: saisis-les à la main ou regarde dans darts-o-cam."
	case 1:
		return "Seule 1 caméra sur " + strconv.Itoa(cameras) + " à la cible «\u00a0" + board + "\u00a0» détecte les fléchettes\u00a0: regarde dans darts-o-cam."
	}
	return "Seules " + strconv.Itoa(watching) + " caméras sur " + strconv.Itoa(cameras) + " à la cible «\u00a0" + board + "\u00a0» détectent les fléchettes\u00a0: regarde dans darts-o-cam."
}
func (textsFR) SmallFrames(board, camera string, width, height int) string {
	return "La caméra «\u00a0" + camera + "\u00a0» à la cible «\u00a0" + board + "\u00a0» ne fournit que " + strconv.Itoa(width) + "×" + strconv.Itoa(height) + " pixels et détecte donc mal les fléchettes. Souvent, sa connexion USB est trop lente\u00a0: branche-la sur un autre port USB ou utilise un autre câble, puis reconnecte les caméras dans darts-o-cam."
}
func (textsFR) GridMismatch(board, camera string) string {
	return "Le calibrage de la caméra «\u00a0" + camera + "\u00a0» à la cible «\u00a0" + board + "\u00a0» ne correspond plus à la cible, la caméra a peut-être été déplacée\u00a0: calibre-la à nouveau dans darts-o-cam."
}
func (textsFR) BoardWarning(board string) string {
	return "darts-o-cam signale un problème à la cible «\u00a0" + board + "\u00a0»\u00a0: regarde dans darts-o-cam."
}
func (textsFR) ErrCantLeave() string {
	return "Tu ne peux pas quitter cette partie."
}
func (textsFR) EnterDart() string     { return "Saisir une fléchette" }
func (textsFR) HideKeypad() string    { return "Masquer le clavier" }
func (textsFR) ShowKeypad() string    { return "Afficher le clavier" }
func (textsFR) ShowDartboard() string { return "Afficher la cible" }
func (textsFR) PlayOnBoard() string   { return "Jouer sur cette cible" }
func (textsFR) RemoveBoard() string   { return "Pas de cible\u00a0: saisir les fléchettes à la main" }
func (textsFR) RemoveBoardConfirm() string {
	return "Retirer tes joueurs de la cible\u00a0? À partir de maintenant, tu saisis leurs fléchettes à la main, par exemple parce que la cible est cassée."
}
func (textsFR) BoardInUseConfirm() string {
	return "Une autre partie se joue sur cette cible. Amener la cible dans cette partie\u00a0? L’autre partie continue sans cible."
}
func (textsFR) AbortGameConfirm() string {
	return "Annuler vraiment la partie\u00a0? Elle ne comptera pas dans les statistiques."
}

func (textsFR) WinsGame(name string) string  { return "🏆 " + name + " gagne\u00a0!" }
func (textsFR) Duration(clock string) string { return "Durée " + clock }
func (textsFR) NewGame() string              { return "Nouvelle partie" }
func (textsFR) GameAborted() string          { return "Partie annulée" }
func (textsFR) CheckoutSuggestion() string   { return "Finish suggéré" }
func (textsFR) PullDarts() string            { return "Retire les fléchettes" }
func (textsFR) ThenSet(n int) string {
	return "Ensuite, le set " + strconv.Itoa(n) + " commence."
}
func (textsFR) ThenLeg(n int) string {
	return "Ensuite, la manche " + strconv.Itoa(n) + " commence."
}
func (textsFR) ThenPlayer(name string) string {
	return "Ensuite, c’est au tour de " + name + "."
}
func (textsFR) CameraSeesTakeout() string {
	return "La caméra remarque seule le retrait des fléchettes."
}
func (textsFR) DartsPulled() string       { return "Fléchettes retirées" }
func (textsFR) UndoLastDart() string      { return "↶ Annuler la dernière fléchette" }
func (textsFR) Starts(name string) string { return name + " commence\u00a0!" }
func (textsFR) SetTo(name string) string  { return "Set pour " + name + "\u00a0!" }
func (textsFR) LegTo(name string) string  { return "Manche pour " + name + "\u00a0!" }
func (textsFR) Win() string               { return "Victoire" }
func (textsFR) ToThrow() string           { return "à jouer" }
func (textsFR) Next() string              { return "suivant" }
func (textsFR) SetsWon(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "set gagné", "sets gagnés")
}
func (textsFR) LegsWon(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "manche gagnée", "manches gagnées")
}
func (textsFR) Remaining() string   { return "Reste" }
func (textsFR) Average3() string    { return "Moy. 3 fl." }
func (textsFR) AverageHint() string { return "Points pour 3 fléchettes" }
func (textsFR) Target() string      { return "Objectif" }
func (textsFR) HitRate() string     { return "Taux de réussite" }

func (textsFR) Multiplier() string  { return "Multiplicateur" }
func (textsFR) Single() string      { return "Simple" }
func (textsFR) Dartboard() string   { return "Cible" }
func (textsFR) HeatNoDarts() string { return "Aucune fléchette repérée par les caméras" }
func (textsFR) Miss() string        { return "Raté" }
func (textsFR) Hit() string         { return "Touché" }
func (textsFR) OtherNumber() string { return "Saisir un autre numéro" }
func (textsFR) Correct() string     { return "Corriger" }
func (textsFR) CorrectDart() string { return "Corriger la fléchette\u00a0:" }
func (textsFR) DartBy(dart, name string) string {
	return dart + " de " + name
}
func (textsFR) CorrectHint() string {
	return "Choisis ce qui a été touché à la place\u00a0; points, reste et statistiques sont recalculés."
}
func (textsFR) Cancel() string { return "Annuler" }
func (textsFR) BullOffRule(name string) string {
	return name + " lance sur le bull. Le plus proche commence\u00a0; en cas d’égalité, les joueurs à égalité relancent."
}
func (textsFR) BullOffAgain() string { return "Départage" }
func (textsFR) BullOffTie() string {
	return "Égalité\u00a0! Qui était le plus proche\u00a0? Sinon, relancez."
}
func (textsFR) WasCloser(name string) string {
	return name + " était plus proche"
}

func (textsFR) History() string    { return "Historique" }
func (textsFR) Statistics() string { return "Statistiques" }
func (textsFR) Player() string     { return "Joueur" }
func (textsFR) Round() string      { return "Tour" }
func (textsFR) Darts() string      { return "Fléchettes" }
func (textsFR) Highest() string    { return "Maximum" }
func (textsFR) Hits() string       { return "Touchés" }
func (textsFR) Finished() string   { return "✓ terminé" }

func (textsFR) ErrInput() string       { return "Saisie invalide." }
func (textsFR) ErrTripleBull() string  { return "Il n’existe pas de triple bull." }
func (textsFR) ErrNoSuchField() string { return "Cette zone n’existe pas." }
func (textsFR) ErrChangesThrowers() string {
	return "Cette correction changerait qui a lancé les fléchettes suivantes (par exemple un bust au milieu d’une volée). Annule plutôt les fléchettes suivantes et saisis-les à nouveau."
}
func (textsFR) ErrEndsEarlier() string {
	return "Avec cette correction, la partie aurait été terminée avant des fléchettes suivantes. Annule plutôt les fléchettes suivantes."
}
func (textsFR) ErrNoBullOffTie() string {
	return "Personne n’est à égalité au tir au bull pour le moment."
}
func (textsFR) ErrNoInvitation() string { return "Cette invitation n’existe plus." }
func (textsFR) ErrCompleted() string {
	return "Le résultat est définitif, la partie ne peut plus être modifiée."
}
func (textsFR) Offline() string {
	return "Pas de connexion au serveur – réessaie dans un instant."
}
func (textsFR) ErrNotOver() string               { return "La partie n’est pas encore terminée." }
func (textsFR) NewVersion(version string) string { return "Version " + version + " disponible" }
func (textsFR) ErrGameOver() string              { return "La partie est déjà terminée." }
func (textsFR) ErrPullDartsFirst() string {
	return "Retire d’abord les fléchettes, ensuite ce sera au joueur suivant."
}
func (textsFR) ErrNotReady() string      { return "Tous les invités n’ont pas encore accepté." }
func (textsFR) ErrAborted() string       { return "La partie a été annulée." }
func (textsFR) ErrNothingToUndo() string { return "Il n’y a aucune fléchette à annuler." }
func (textsFR) ErrForbidden() string {
	return "Tu n’as pas le droit de faire cela dans cette partie."
}

func (textsFR) HomeTitle() string { return "Accueil" }
func (textsFR) FriendRequests(n int) string {
	if n == 1 {
		return "Tu as une nouvelle demande d’ami."
	}
	return "Tu as " + strconv.Itoa(n) + " nouvelles demandes d’ami."
}
func (textsFR) Show() string                    { return "Voir" }
func (textsFR) Tournaments() string             { return "Tournois" }
func (textsFR) TournamentInvitations() string   { return "Invitations à des tournois" }
func (textsFR) WithPlayers(names string) string { return "avec " + names }
func (textsFR) PlayerCount(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "joueur", "joueurs")
}
func (textsFR) GuestsHint() string {
	return "Pour les joueurs sans compte à eux. Toi seul les vois."
}
func (textsFR) Name() string          { return "Nom" }
func (textsFR) GuestName() string     { return "Nom du joueur invité" }
func (textsFR) Add() string           { return "Ajouter" }
func (textsFR) RecentGames() string   { return "Dernières parties" }
func (textsFR) StatusAborted() string { return "annulée" }
func (textsFR) StatusWaiting() string { return "en attente" }
func (textsFR) StatusOver() string    { return "terminée" }
func (textsFR) StatusRunning() string { return "en cours" }
func (textsFR) SingleGame() string    { return "Partie simple" }
func (textsFR) Knockout() string      { return "Tournoi à élimination directe" }
func (textsFR) RoundRobin() string    { return "Tous contre tous" }
func (textsFR) TournamentHint(min, max int) string {
	return "Un tournoi demande de " + strconv.Itoa(min) + " à " + strconv.Itoa(max) + " joueurs\u00a0; l’ordre est tiré au sort, chaque partie a les réglages choisis ici."
}
func (textsFR) Legs() string        { return "Manches" }
func (textsFR) LegsToWin() string   { return "Manches pour gagner" }
func (textsFR) SetsToWin() string   { return "Sets pour gagner" }
func (textsFR) MoreOptions() string { return "Plus d’options" }
func (textsFR) LegsHint() string {
	return "Celui qui finit gagne la manche aussitôt\u00a0; chaque manche est commencée par le joueur suivant. Avec des sets, cela vaut pour chaque set."
}
func (textsFR) NoSets() string { return "Sans sets" }
func (textsFR) SetsHint() string {
	return "Celui qui gagne le premier les manches d’un set gagne le set\u00a0; chaque set est commencé par le joueur suivant."
}
func (textsFR) WhoStarts() string { return "Qui commence" }
func (textsFR) BullOffOptionHint() string {
	return "– le plus proche du bull\u00a0; avec les caméras, au millimètre"
}
func (textsFR) TurnLimit() string   { return "Temps par volée" }
func (textsFR) NoTurnLimit() string { return "Illimité" }
func (textsFR) QuickMatch() string  { return "Partie rapide" }
func (textsFR) QuickMatchHint() string {
	return "Joue contre quelqu’un de ton niveau environ\u00a0: tu rejoins une partie qui attend, ou tu attends toi-même un adversaire. Plus la recherche dure, plus l’écart peut être grand. X01 501 avec double-out, Tour de l’horloge avec le bull à la fin, entraînement par segments (intérieur, extérieur, double, triple, 20 touchés) ou Cricket standard, une manche, une minute par volée."
}
func (textsFR) FindOpponent() string { return "Trouver un adversaire" }
func (textsFR) QuickMatchWaiting() string {
	return "Recherche d’un adversaire de ton niveau environ. Plus tu attends, plus l’écart peut être grand\u00a0; garde cette page ouverte, la partie démarre toute seule."
}
func (textsFR) Strength() string    { return "Niveau" }
func (textsFR) AboutMine() string   { return "À peu près comme moi" }
func (textsFR) FilterBull() string  { return "Bull à la fin" }
func (textsFR) FilterSkips() string { return "Sauts avec double/triple" }
func (textsFR) TurnTime(seconds int) string {
	switch {
	case seconds == 60:
		return "1 minute"
	case seconds%60 == 0:
		return strconv.Itoa(seconds/60) + " minutes"
	}
	return strconv.Itoa(seconds) + " secondes"
}
func (textsFR) TurnLimitHint(skips int) string {
	return "Celui qui prend plus de temps passe son tour, et après " + strconv.Itoa(skips) + " tours passés d’affilée, il quitte la partie."
}
func (textsFR) RoundLimit() string {
	return "Nombre maximal de tours par manche"
}
func (textsFR) RoundLimitHint() string {
	return "Après le dernier tour, le joueur en tête gagne la manche\u00a0: à X01 le plus petit reste, au Tour de l’horloge l’objectif le plus avancé, à l’entraînement par segments le plus de touchés, au Cricket le plus de points (au Cut-Throat le moins), puis le plus de marques. Entre joueurs à égalité, celui qui a lancé plus tard dans le tour gagne. Le lancer libre s’arrête là."
}
func (textsFR) MaxRounds(n int) string {
	return strconv.Itoa(n) + " tours au maximum"
}
func (textsFR) RoundOf(n, limit int) string {
	return "Tour " + strconv.Itoa(n) + "/" + strconv.Itoa(limit)
}
func (textsFR) TurnTimeLeft() string    { return "Temps restant pour la volée" }
func (textsFR) Players() string         { return "Joueurs" }
func (textsFR) InviteFriends() string   { return "Inviter des amis" }
func (textsFR) NoFriendsBefore() string { return "Ajoute d’autres comptes sous " }
func (textsFR) NoFriendsAfter() string  { return " pour les inviter." }
func (textsFR) ManageFriends() string   { return "Gérer" }
func (textsFR) Board() string           { return "Cible" }
func (textsFR) NoBoard() string         { return "aucune" }
func (textsFR) X01Description() string {
	return "Descends de 301, 501 ou 701 jusqu’à exactement 0."
}
func (textsFR) CricketDescription() string {
	return "Ferme les 15 à 20 (ou 10 à 20) et le bull avec trois marques chacun, puis marque des points sur ce que tes adversaires n’ont pas fermé."
}
func (textsFR) FreeThrowDescription() string {
	return "Lance où tu veux\u00a0: pas de score, pas de gagnant. Tes fléchettes vont dans ta carte de chaleur."
}
func (textsFR) CricketVariant() string { return "Variante" }
func (textsFR) CricketVariantHint() string {
	return "Standard\u00a0: tu marques des points sur les numéros que tes adversaires n’ont pas fermés, et tu gagnes avec tous les numéros fermés si personne n’a plus de points. Cut-Throat\u00a0: les points vont plutôt à tes adversaires, et tu gagnes si personne n’en a moins."
}
func (textsFR) CricketNumbers() string { return "Numéros" }
func (textsFR) CricketNumbersHint() string {
	return "10–20 ajoute les numéros 10 à 14, aussi appelé Tactics."
}
func (textsFR) StartScore() string           { return "Score de départ" }
func (textsFR) CheckOutWith() string         { return "Finir avec" }
func (textsFR) AnyDart() string              { return "n’importe quelle fléchette" }
func (textsFR) DoubleOrTriple() string       { return "double ou triple" }
func (textsFR) StartMode(mode string) string { return "Démarrer " + mode }
func (textsFR) Rules() string                { return "Règles" }
func (textsFR) ChooseMode() string           { return "Choisis d’abord un mode de jeu." }

func (textsFR) BoardsHint() string {
	return "Tes cibles, par exemple une à la cave et une au club. Au démarrage d’une partie, tu choisis la cible sur laquelle on joue\u00a0; ses caméras saisissent alors les lancers toutes seules."
}
func (textsFR) CameraTokenFor(board string) string {
	return "Jeton de caméra pour «\u00a0" + board + "\u00a0»"
}
func (textsFR) TokenShownOnce() string {
	return "Il n’est affiché que maintenant. Saisis les deux dans darts-o-cam, sur l’ordinateur avec les caméras, sous «\u00a0Paramètres\u00a0»\u00a0:"
}
func (textsFR) Server() string      { return "Serveur" }
func (textsFR) CameraToken() string { return "Jeton de caméra" }
func (textsFR) CalibrationHint() string {
	return "Le calibrage reste sur l’ordinateur avec les caméras, pas sur ce serveur\u00a0: darts-o-cam s’en charge là-bas."
}
func (textsFR) DownloadCam() string       { return "Télécharger darts-o-cam" }
func (textsFR) CameraTokenActive() string { return "Jeton de caméra actif" }
func (textsFR) CreateCameraToken() string { return "Créer un jeton de caméra" }
func (textsFR) NewCameraToken() string    { return "Créer un nouveau jeton de caméra" }
func (textsFR) Delete() string            { return "Supprimer" }
func (textsFR) BoardNameExample() string  { return "Nom, par ex. cave" }
func (textsFR) BoardName() string         { return "Nom de la cible" }

func (textsFR) Login() string        { return "Se connecter" }
func (textsFR) Register() string     { return "S’inscrire" }
func (textsFR) Username() string     { return "Nom d’utilisateur" }
func (textsFR) Password() string     { return "Mot de passe" }
func (textsFR) NoAccountYet() string { return "Pas encore de compte\u00a0?" }
func (textsFR) UsernameHint() string {
	return "3 à 32 caractères\u00a0: lettres, chiffres, point, tiret ou tiret bas. Les autres t’invitent à des parties avec."
}
func (textsFR) Email() string         { return "E-mail" }
func (textsFR) EmailOptional() string { return "E-mail (facultatif)" }
func (textsFR) EmailHint() string {
	return "Facultatif. Rien n’y est envoyé pour l’instant\u00a0; il est seulement enregistré avec le compte. Laisse vide pour le supprimer."
}
func (textsFR) SaveEmail() string { return "Enregistrer" }
func (textsFR) IncognitoHint() string {
	return "Tes amis te voient hors ligne\u00a0: ni que tu es en ligne ni que tu es en partie. Toi, tu vois toujours leur statut."
}
func (textsFR) AppearOffline() string { return "Apparaître hors ligne" }
func (textsFR) ErrInvalidEmail() string {
	return "Saisis une adresse e-mail valide, ou laisse le champ vide."
}
func (textsFR) ErrEmailTaken() string {
	return "Un autre compte utilise déjà cette adresse e-mail."
}
func (textsFR) ErrTooManyLogins() string {
	return "Trop de tentatives échouées. Réessaie dans quelques minutes."
}
func (textsFR) ErrCaptcha() string {
	return "Passe la vérification que tu n’es pas un robot et réessaie."
}
func (textsFR) DisplayName() string { return "Nom affiché" }
func (textsFR) DisplayNameHint() string {
	return "Ton nom dans les parties. Laisse vide pour utiliser le nom d’utilisateur."
}
func (textsFR) PasswordHint() string  { return "Au moins 8 caractères." }
func (textsFR) CreateAccount() string { return "Créer un compte" }
func (textsFR) RegistrationClosed() string {
	return "Ce serveur n’accepte pas de nouvelles inscriptions pour le moment."
}
func (textsFR) AlreadyRegistered() string { return "Déjà inscrit\u00a0?" }

func (textsFR) FriendsHint() string {
	return "Tu ne peux inviter que des amis à des parties. Une amitié compte dès que l’autre accepte ta demande."
}
func (textsFR) SendRequest() string     { return "Envoyer la demande" }
func (textsFR) RequestsToYou() string   { return "Demandes reçues" }
func (textsFR) AcceptRequest() string   { return "Accepter" }
func (textsFR) DeclineRequest() string  { return "Refuser" }
func (textsFR) YourFriends() string     { return "Tes amis" }
func (textsFR) NoFriendsYet() string    { return "Pas encore d’amis." }
func (textsFR) Remove() string          { return "Retirer" }
func (textsFR) SentRequests() string    { return "Demandes envoyées" }
func (textsFR) WithdrawRequest() string { return "Retirer" }
func (textsFR) PresencePlaying() string { return "En partie" }

func (textsFR) TargetTraining() string    { return "Entraînement par objectifs" }
func (textsFR) AllTargetGames() string    { return "Tous les jeux d’objectifs" }
func (textsFR) TrainingSequences() string { return "Séquences" }
func (textsFR) TargetAccuracy() string    { return "Réussite par type d’objectif" }
func (textsFR) TargetAccuracyHint() string {
	return "Touchés / tentatives. Chaque fléchette compte pour l’objectif visé, où qu’elle atterrisse."
}
func (textsFR) NoTargetAttempts() string {
	return "Pas encore de tentatives issues de jeux d’objectifs terminés."
}

func (textsFR) StatsHint() string {
	return "Sur toutes les parties et tous les tournois terminés, pour toi et tes joueurs invités."
}
func (textsFR) NoFinishedGames() string { return "Pas encore de parties terminées." }
func (textsFR) Heatmap() string         { return "Où atterrissent tes fléchettes" }
func (textsFR) AllModes() string        { return "Tous les modes" }
func (textsFR) RatePlayers() string     { return "Note tes adversaires" }
func (textsFR) RatePlayersHint() string {
	return "Les autres voient la part de pouces levés à partir de 3 évaluations, par exemple dans la liste des parties ouvertes."
}
func (textsFR) ThumbUp() string         { return "Bon adversaire" }
func (textsFR) ThumbDown() string       { return "Mauvais adversaire" }
func (textsFR) RatingsReceived() string { return "Pouces reçus d’autres joueurs" }
func (textsFR) LeftEarly() string       { return "Quittés en cours (parties / tournois)" }
func (textsFR) BoardRequired() string   { return "Cible requise" }
func (textsFR) BoardOnlyOption() string {
	return "Seuls les joueurs avec une cible peuvent participer"
}
func (textsFR) BoardOnlyHint() string {
	return "Tout le monde a besoin d’une cible, toi et tes amis invités aussi\u00a0: les caméras signalent les fléchettes, personne n’a à les saisir, et la partie roule."
}
func (textsFR) NeedsBoard() string { return "Tu as besoin d’une cible pour rejoindre." }
func (textsFR) ErrBoardRequired() string {
	return "Cette partie est réservée aux joueurs avec une cible. Choisis-en une."
}
func (textsFR) ErrBoardBusy() string {
	return "Cette cible est dans une partie en cours qui en a besoin, elle ne peut donc pas être prise."
}
func (textsFR) ErrStarted() string { return "Cela a déjà commencé." }
func (textsFR) LobbyHint() string {
	return "Ajoute tes joueurs et invite des amis, puis démarre. Celui qui lance en premier est tiré au sort au démarrage."
}
func (textsFR) FirstPlayerHint() string {
	return "Qui est en premier dans la salle d’attente\u00a0; ajoute-y d’autres joueurs et invite des amis."
}
func (textsFR) StartsWhenFull() string {
	return "Ouvert aux inconnus\u00a0: démarre tout seul dès que toutes les places sont prises."
}
func (textsFR) StartTournament() string { return "Démarrer le tournoi" }
func (textsFR) NewGuest() string        { return "Nouvel invité" }
func (textsFR) AgainstPeople() string   { return "Contre des humains" }
func (textsFR) AgainstBots() string     { return "Contre des bots" }
func (textsFR) Opponents() string       { return "Adversaires" }
func (textsFR) BotStrength() string     { return "Niveau" }
func (textsFR) BotMark(spread, strength string) string {
	return "(bot, " + spread + ", " + strength + ")"
}
func (t textsFR) BotAverage(average float64) string {
	return "≈ " + strconv.Itoa(int(math.Round(average))) + " de moyenne"
}
func (t textsFR) BotHitRate(rate float64) string { return "≈ " + t.Percent(rate) + " de réussite" }
func (t textsFR) BotMPR(mpr float64) string      { return "≈ " + t.Decimal(mpr) + " MPR" }
func (textsFR) ErrNoBots() string {
	return "Les bots ne jouent que dans des parties avec un gagnant que vous organisez vous-mêmes, pas dans des parties ouvertes aux inconnus ni dans des tournois."
}
func (textsFR) ErrNoWinner() string {
	return "Le lancer libre n’a pas de gagnant\u00a0: il ne peut pas se jouer en manches ou en sets, avec un tir au bull, ouvert aux inconnus ou en tournoi."
}
func (textsFR) ErrBotBoard() string { return "Un bot ne lance sur aucune cible." }
func (textsFR) BotThrows() string   { return "Le bot lance" }
func (textsFR) ErrTooManyBots(max int) string {
	return "Tu peux avoir au plus " + strconv.Itoa(max) + " bots, et tous sont en partie."
}
func (t textsFR) ErrBotSpread(min, max float64) string {
	return "La dispersion d’un bot doit être comprise entre " + t.Decimal(min) + " et " + t.Decimal(max) + " mm."
}
func (textsFR) Invite() string          { return "Inviter" }
func (textsFR) RemoveFromLobby() string { return "Retirer" }
func (textsFR) Save() string            { return "Enregistrer" }
func (textsFR) Guests() string          { return "Invités" }
func (textsFR) NoGuests() string {
	return "Pas encore d’invités. Tu les ajoutes dans la salle d’attente d’une partie."
}
func (textsFR) ErrPlayerBusy(name string) string {
	return name + " est déjà dans une autre partie ou un autre tournoi."
}
func (textsFR) HeatmapDarts(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "fléchette vue", "fléchettes vues") + " par la caméra"
}
func (textsFR) HeatmapNone() string {
	return "Les fléchettes que la caméra voit apparaîtront ici."
}
func (textsFR) Count180() string       { return "180" }
func (textsFR) GamesWinsLegs() string  { return "Parties / victoires / manches" }
func (textsFR) SetsWonLabel() string   { return "Sets gagnés" }
func (textsFR) TournamentsWon() string { return "Tournois / gagnés" }
func (textsFR) HighestFinish() string  { return "Meilleur finish" }
func (textsFR) BestLeg() string        { return "Meilleure manche" }
func (textsFR) AvgLegTime() string     { return "Durée moyenne d’une manche" }
func (textsFR) AvgGameTime() string    { return "Durée moyenne d’une partie" }
func (textsFR) NDarts(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "fléchette", "fléchettes")
}
func (textsFR) Games() string       { return "Parties" }
func (textsFR) DartsHits() string   { return "Fléchettes / touchés" }
func (textsFR) DartsMarks() string  { return "Fléchettes / marques" }
func (textsFR) Marks() string       { return "Marques" }
func (textsFR) NMarks(n int) string { return strconv.Itoa(n) + " " + pluralFR(n, "marque", "marques") }
func (textsFR) PointsGiven() string { return "Points donnés" }

func (textsFR) InvitedToTournament() string {
	return "Tu es invité à ce tournoi."
}
func (textsFR) WinsTournament(name string) string {
	return "🏆 " + name + " remporte le tournoi\u00a0!"
}
func (textsFR) LeaveTournament() string { return "Quitter le tournoi" }
func (textsFR) LeaveTournamentConfirm() string {
	return "Quitter vraiment le tournoi\u00a0? Les autres continuent sans toi, et les matchs que tu n’as pas joués vont à tes adversaires."
}
func (textsFR) YouLeftTournament() string {
	return "Tu as quitté ce tournoi. Tu peux toujours le consulter."
}
func (textsFR) Walkover() string      { return "par forfait" }
func (textsFR) LeaveAndRetry() string { return "Le quitter et créer le nouveau" }
func (textsFR) Bracket() string       { return "Tableau" }
func (t textsFR) RoundName(rounds, round int) string {
	switch rounds - round {
	case 0:
		return "Finale"
	case 1:
		return "Demi-finales"
	case 2:
		return "Quarts de finale"
	case 3:
		return "Huitièmes de finale"
	case 4:
		return "Seizièmes de finale"
	}
	return t.RoundN(round)
}
func (textsFR) Bye() string           { return "exempt" }
func (textsFR) Open() string          { return "ouvert" }
func (textsFR) StartGame() string     { return "Démarrer la partie" }
func (textsFR) RunningToGame() string { return "en cours – vers la partie" }
func (textsFR) ToGame() string        { return "vers la partie" }
func (textsFR) Table() string         { return "Classement" }
func (textsFR) Wins() string          { return "Victoires" }
func (textsFR) TieBreakHint(unit string) string {
	return "À égalité de victoires, la différence de " + strings.ToLower(unit) + " (gagnés moins perdus) décide, puis le plus grand nombre gagné, puis le tirage au sort."
}
func (textsFR) TournamentStatsHint() string { return "Sur les parties terminées de ce tournoi." }

func (textsFR) ErrLogin() string         { return "Nom d’utilisateur ou mot de passe incorrect." }
func (textsFR) ErrUsernameTaken() string { return "Ce nom d’utilisateur est déjà pris." }
func (textsFR) ErrRegisterInput() string {
	return "Vérifie le nom d’utilisateur (3 à 32 caractères\u00a0: lettres, chiffres, . - _) et le mot de passe (au moins 8 caractères)."
}
func (textsFR) ErrEnterName() string { return "Saisis un nom." }
func (textsFR) ErrGuestNameTaken() string {
	return "Tu as déjà un joueur portant ce nom."
}
func (textsFR) ErrGameNotStarted() string {
	return "La partie n’a pas pu être démarrée. Vérifie les réglages."
}
func (textsFR) ErrTournamentPlayers(min, max int) string {
	return "Un tournoi demande de " + strconv.Itoa(min) + " à " + strconv.Itoa(max) + " joueurs\u00a0: toi, des invités et des amis invités."
}
func (textsFR) ErrUnknownUser(username string) string {
	return "Il n’existe aucun compte avec le nom d’utilisateur «\u00a0" + username + "\u00a0»."
}
func (textsFR) ErrNotFriend(username string) string {
	return "«\u00a0" + username + "\u00a0» n’est pas ton ami, tu ne peux donc pas l’inviter."
}
func (textsFR) ErrInviteSelf() string {
	return "Tu ne peux pas t’inviter toi-même. Coche-toi plutôt parmi les joueurs."
}
func (textsFR) ErrAlreadyFriends() string {
	return "Vous êtes déjà amis, ou la demande est en attente."
}
func (textsFR) ErrFriendSelf() string { return "Tu ne peux pas t’ajouter toi-même comme ami." }
func (textsFR) ErrMatchNotStartable() string {
	return "Cette partie ne peut pas être démarrée pour le moment."
}

func (textsFR) SegmentTraining() string { return "Entraînement par segments" }

func (textsFR) ShanghaiRules() string {
	return "Tout le monde lance sur le même numéro à chaque tour, dans l’ordre croissant. Seul ce numéro rapporte des points. Un simple, un double et un triple dans une même volée font gagner la manche immédiatement, dans n’importe quel ordre. Sinon, le meilleur score gagne après le dernier tour."
}

func (textsFR) ShanghaiRequirements() string {
	return "Le Shanghai utilise un même numéro entier par tour pour tous, dans l’ordre croissant."
}

func (textsFR) TrainingPresets() string     { return "Préréglages d’entraînement" }
func (textsFR) TrainingDoublesOnly() string { return "Doubles uniquement" }
func (textsFR) TrainingTriplesOnly() string { return "Triples uniquement" }

func (textsFR) SegmentTrainingDescription() string {
	return "Par défaut, tout le monde reçoit le même objectif aléatoire à chaque tour. «\u00a0Simple\u00a0» compte l’une ou l’autre zone simple. «\u00a0N’importe quelle zone\u00a0» compte les simples, doubles et triples du numéro choisi. Personnalise les objectifs et la façon de gagner ci-dessous."
}

func (textsFR) AnyField() string { return "N’importe quelle zone" }

func (textsFR) Inner() string { return "Intérieur" }

func (textsFR) Outer() string { return "Extérieur" }

func (textsFR) TargetFields() string { return "Zones visées · en choisir au moins une" }

func (textsFR) HitsToWin() string { return "Touchés pour gagner une manche" }

func (textsFR) CustomTraining() string { return "Personnaliser l’entraînement" }

func (textsFR) TrainingRange() string { return "Numéros de / à" }

func (textsFR) TrainingStart() string { return "Plus petit numéro" }

func (textsFR) TrainingEnd() string { return "Plus grand numéro" }

func (textsFR) TrainingOrder() string { return "Ordre des objectifs" }

func (textsFR) TrainingRandom() string { return "Aléatoire" }

func (textsFR) TrainingUp() string { return "Croissant" }

func (textsFR) TrainingDown() string { return "Décroissant" }

func (textsFR) TrainingPersonal() string { return "Objectifs propres à chaque joueur" }

func (textsFR) TrainingShared() string { return "Objectif commun" }

func (textsFR) TrainingChange() string {
	return "Étapes par changement d’objectif (0 = chaque tour)"
}

func (textsFR) TrainingAll() string {
	return "Gagner en touchant chaque objectif au moins une fois"
}

func (textsFR) TrainingWinCondition() string   { return "Comment gagner une manche" }
func (textsFR) TrainingFinishSequence() string { return "Atteindre la fin de la séquence" }
func (textsFR) TrainingSequenceRequirements() string {
	return "Atteindre la fin de la séquence demande un ordre croissant, des objectifs propres à chaque joueur et une étape par changement d’objectif."
}
func (textsFR) TrainingBullFinish() string {
	return "Le bull vient en dernier et ne peut pas être sauté."
}
func (textsFR) TrainingProgress() string { return "Progression" }

func (textsFR) TrainingSkips() string {
	return "Avec les sauts, un double ou un triple sur l’objectif avance de 2 ou 3 étapes et compte pour un touché."
}

func (textsFR) TrainingSkipsUnavailable() string {
	return "Les sauts ne s’appliquent que lorsque tu joues jusqu’à un nombre de touchés avec au moins une étape par changement, ou jusqu’à la fin de la séquence."
}

func (textsFR) TrainingAfterSteps(n int) string {
	return fmt.Sprintf("Après %d %s", n, pluralFR(n, "étape", "étapes"))
}

func (textsFR) TrainingHint() string {
	return "Pour une zone fixe, choisis un type de zone et deux fois le même numéro. Pour s’entraîner au bull seul, ne sélectionne que Bull. Quand les objectifs changent après des touchés, chaque touché fait avancer d’une étape par défaut. Avec des objectifs communs, les étapes de tout le monde comptent pour le changement. Seuls tes propres touchés comptent pour ta victoire."
}

func (textsFR) TrainingEachRound() string { return "Chaque tour" }

func (textsFR) TrainingCleared() string { return "Objectifs atteints" }

func (textsFR) TrainingSwitch() string { return "Changement d’objectif" }

func (textsFR) ErrTrainingRange() string {
	return "Choisis des numéros de 1 à 20, le plus petit d’abord. Pour un seul numéro, saisis-le deux fois."
}

func (textsFR) ErrTrainingTarget() string { return "Choisis au moins un type de zone ou le bull." }

func (textsFR) TrainingGoalCount(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "objectif", "objectifs") + " à toucher"
}
func (textsFR) TrainingGoalScoring() string {
	return "À la limite de tours, celui qui a touché le plus d’objectifs différents gagne. Les touchés répétés comptent pour la précision et pour tout changement d’objectif après touchés. Chaque objectif rapporte un point une seule fois."
}
func (textsFR) TrainingGoalLimit(n int) string {
	return fmt.Sprintf("Avec un objectif par tour, la manche se décidera à la limite de %d tours. Choisis moins d’objectifs ou change d’objectif après des touchés pour qu’il soit possible de tous les toucher.", n)
}
