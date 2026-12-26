package camui

import (
	"strconv"
	"strings"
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

func (textsFR) Number(f float64, digits int) string {
	return strings.Replace(strconv.FormatFloat(f, 'f', digits, 64), ".", ",", 1)
}

func (textsFR) NavCameras() string               { return "Caméras" }
func (textsFR) NavAddCamera() string             { return "Ajouter une caméra" }
func (textsFR) NavSettings() string              { return "Paramètres" }
func (textsFR) NewVersion(version string) string { return "Version " + version + " disponible" }
func (textsFR) Back() string                     { return "Retour" }
func (textsFR) DetectionRunning(cameras int) string {
	if cameras == 1 {
		return "La détection tourne avec 1 caméra."
	}
	return "La détection tourne avec " + strconv.Itoa(cameras) + " caméras."
}
func (textsFR) DetectionWaiting() string           { return "La détection attend une caméra calibrée." }
func (textsFR) DetectionStopped(err string) string { return "Détection arrêtée\u00a0: " + err }
func (textsFR) DetectionOff() string               { return "La détection est désactivée." }

func (textsFR) TurnDetectionOff() string { return "Désactiver la détection" }
func (textsFR) TurnDetectionOn() string  { return "Activer la détection" }
func (textsFR) ThrowsGoTo() string       { return "Les lancers vont vers" }
func (textsFR) NotConnectedBefore() string {
	return "Pas connecté à un serveur\u00a0: les lancers détectés apparaissent seulement ici. Saisis sous "
}
func (textsFR) NotConnectedAfter() string {
	return " le serveur darts-o-mat et le jeton de caméra de la cible."
}
func (textsFR) NoCameras() string {
	return "Pas encore de caméras. Ajoute les caméras de ta cible sous «\u00a0Ajouter une caméra\u00a0» et calibre-les avec une cible vide."
}
func (textsFR) SlowJPEG() string {
	return "libjpeg-turbo n’est pas installé, darts-o-cam a donc besoin d’environ trois fois plus de puissance de calcul pour les caméras. Installe-le avec le gestionnaire de logiciels de ton système (Debian/Raspberry Pi OS\u00a0: libturbojpeg0, Ubuntu/Linux Mint\u00a0: libturbojpeg, Fedora\u00a0: turbojpeg, Arch\u00a0: libjpeg-turbo), puis redémarre darts-o-cam."
}
func (textsFR) CalibrateHintBefore() string { return "Calibre chaque caméra une fois avec une" }
func (textsFR) EmptyBoard() string          { return "cible vide" }
func (textsFR) CalibrateHintAfter() string {
	return "\u00a0; ensuite, la grille de la cible se superpose à son image et la détection l’utilise aussitôt."
}
func (textsFR) RefreshImages() string      { return "Actualiser les images" }
func (textsFR) Reconnect() string          { return "Reconnecter les caméras" }
func (textsFR) ReconnectHint() string      { return "Après avoir branché ou débranché une caméra." }
func (textsFR) ImageOf(name string) string { return "Image de " + name }
func (textsFR) PixelsPerMM() string        { return "Pixels par millimètre sur la cible" }
func (textsFR) Calibrated() string         { return "calibrée" }
func (textsFR) NotCalibrated() string      { return "non calibrée" }
func (textsFR) CalibratedForOtherSize(size string) string {
	return "Calibrée pour " + size + ", mais la caméra fournit maintenant une autre taille\u00a0: calibre-la à nouveau."
}
func (t textsFR) SmallFrames(size string) string {
	return "La caméra ne fournit que " + size + ", bien moins que la taille souhaitée. Souvent, sa connexion USB est trop lente\u00a0: branche-la sur un autre port USB ou directement sur l’ordinateur, ou essaie un autre câble, puis clique sur «\u00a0" + t.Reconnect() + "\u00a0»."
}
func (textsFR) Recalibrate() string      { return "Calibrer à nouveau" }
func (textsFR) Calibrate() string        { return "Calibrer" }
func (textsFR) CheckGrid() string        { return "Vérifier la grille" }
func (textsFR) RefineOnly() string       { return "Calibrage fin uniquement" }
func (textsFR) Remove() string           { return "Retirer" }
func (textsFR) LatestDetections() string { return "Dernières détections" }
func (textsFR) ConfigHint(dir string) string {
	return "Le calibrage et les réglages sont conservés sur cet ordinateur dans " + dir + " et fonctionnent avec n’importe quel serveur darts-o-mat."
}
func (textsFR) ProblemNotConnected() string { return "Non connecté." }
func (textsFR) ProblemMoved() string {
	return "L’image ne correspond plus à celle du calibrage (caméra déplacée\u00a0?). Calibre à nouveau."
}

func (textsFR) NoEvents() string {
	return "Aucune pour l’instant. Elles apparaissent ici dès que la détection voit des lancers."
}
func (textsFR) DartsPulledOut() string { return "Fléchettes retirées" }
func (textsFR) NCameras(n int) string {
	return "(" + strconv.Itoa(n) + " " + pluralFR(n, "caméra", "caméras") + ")"
}
func (textsFR) NotReported(err string) string { return "non saisi\u00a0: " + err }
func (textsFR) NotReportedUnlocated() string {
	return "non envoyé\u00a0: aucune caméra n’a trouvé de fléchette"
}
func (textsFR) ReportedInGame(game string) string { return "saisi dans la partie " + game }
func (textsFR) Sending() string                   { return "envoi en cours …" }
func (textsFR) Resending(err string) string       { return "nouvel essai\u00a0: " + err }
func (textsFR) Miss() string                      { return "Raté" }
func (textsFR) DetectionTitle() string            { return "Détection" }
func (textsFR) UnlocatedNotice() string {
	return "Quelque chose a changé et aucune fléchette n’a été retirée, mais aucune caméra n’a trouvé la fléchette sur la cible\u00a0: comptée comme ratée, sans position."
}
func (textsFR) Camera() string           { return "Caméra" }
func (textsFR) DistanceToCenter() string { return "Distance au centre" }
func (textsFR) Resolution() string       { return "Résolution (px/mm)" }
func (textsFR) Field() string            { return "Zone" }
func (textsFR) Hidden() string           { return "(masquée)" }
func (textsFR) Result() string           { return "✕ Résultat" }
func (textsFR) EventExplanation() string {
	return "Limites\u00a0: triple 99–107 mm, double 162–170 mm, bull jusqu’à 15,9 mm, bullseye jusqu’à 6,35 mm. Résolution\u00a0: pixels par mm à cet endroit, vers le centre / le long de l’anneau. Le résultat combine séparément les distances au centre et les angles, chaque caméra comptant avec sa résolution dans cette direction\u00a0: à partir de trois caméras la médiane pondérée, avec deux la moyenne pondérée (près du centre par coordonnée). Si la pointe d’une caméra aboutit sur une fléchette antérieure («\u00a0masquée\u00a0»), elle ne compte que si aucune autre caméra ne voit la fléchette."
}
func (textsFR) Before() string { return "Avant" }
func (textsFR) After() string  { return "Après" }

func (textsFR) RemoveTitle(name string) string    { return "Retirer " + name }
func (textsFR) RemoveQuestion(name string) string { return "Retirer " + name + "\u00a0?" }
func (textsFR) RemoveHint() string {
	return "La caméra est retirée de la cible, avec son calibrage. Tu pourras la rajouter plus tard et la calibrer à nouveau."
}
func (textsFR) Cancel() string { return "Annuler" }

func (textsFR) CalibrateTitle(name string) string   { return "Calibrer\u00a0: " + name }
func (textsFR) CalibrateHeading(name string) string { return "Calibrer " + name }
func (textsFR) ClickBefore() string                 { return "Clique là où le fil entre le" }
func (textsFR) And() string                         { return "et le" }
func (textsFR) ClickAfter() string                  { return "croise le bord extérieur de l’anneau du double." }
func (textsFR) ClickHint() string {
	return "Approximativement suffit, le calibrage fin corrige le reste. Si l’endroit est masqué ou absent de l’image, passe-le."
}
func (textsFR) AllPointsDone() string { return "Tous les points sont faits." }
func (textsFR) PointsSet(points, min int) string {
	return strconv.Itoa(points) + " " + pluralFR(points, "point placé", "points placés") + ", au moins " + strconv.Itoa(min) + " nécessaires."
}
func (textsFR) Skip() string              { return "Passer" }
func (textsFR) FinishCalibration() string { return "Terminé\u00a0: calibrer finement et enregistrer" }
func (textsFR) StartOver() string         { return "Recommencer (nouvelle image)" }
func (textsFR) ClickImage() string        { return "Image de la caméra, clique ici" }
func (textsFR) ErrTooFewPoints(min int) string {
	return "Il faut au moins " + strconv.Itoa(min) + " points."
}
func (textsFR) ErrPointsDontFit() string { return "Les points ne vont pas ensemble, recommence." }
func (textsFR) ErrRefine(err error) string {
	return "Le calibrage fin a échoué (" + err.Error() + ")\u00a0; la cible est-elle vide et bien visible\u00a0?"
}
func (textsFR) AutoTap() string {
	return "Clique une fois dans l’anneau extérieur étroit (le double) de la zone du 20."
}
func (textsFR) AutoTapHint() string {
	return "La cible doit être vide. N’importe où dans cet anneau convient, tout le reste est trouvé automatiquement."
}
func (textsFR) ByHand() string { return "Cliquer plutôt les croisements de fils à la main" }
func (textsFR) ErrAutoFailed() string {
	return "La cible n’a pas été trouvée automatiquement à partir de ce clic. Clique plutôt les croisements de fils à la main, ou recommence et clique à nouveau sur le double du 20."
}

func (textsFR) CheckTitle(name string) string   { return "Vérifier la grille\u00a0: " + name }
func (textsFR) CheckHeading(name string) string { return "Vérifier la grille de " + name }
func (textsFR) GridWrongTitle() string          { return "La grille ne correspond pas à la cible\u00a0:" }
func (textsFR) GridWrong(found, searched int) string {
	return "seuls " + strconv.Itoa(found) + " bords et fils sur " + strconv.Itoa(searched) + " sont là où la grille les attend."
}
func (textsFR) GridWrongHint() string {
	return "En général, un fil a été confondu pendant le calibrage, par ex. 1/18 au lieu de 20/1. Vérifie bien les numéros (ils sont à l’envers pour certaines caméras) et calibre à nouveau. Recoupe avec les couleurs\u00a0: le double du 20 est rouge, celui du 1 vert."
}
func (textsFR) CheckExplanation() string {
	return "Recherchés sur l’image actuelle\u00a0: les bords des anneaux colorés et les fils entre les numéros. Le bleu est la grille telle que le calibrage voit la cible\u00a0; les points sont les bords et fils trouvés. Si les lignes bleues se superposent aux vrais fils et que presque tous les points sont verts, le calibrage est correct."
}
func (textsFR) FurtherOff() string             { return "plus éloigné" }
func (textsFR) Discarded() string              { return "écarté (par ex. une fléchette devant)" }
func (textsFR) MeanDeviation(px string) string { return "écart moyen " + px + " px" }
func (textsFR) OnlyACheck() string {
	return "Ce n’est qu’une vérification, rien n’est enregistré. Les fléchettes plantées dans la cible montrent des points écartés à leur niveau\u00a0; c’est normal."
}
func (textsFR) FoundFeatures() string { return "Bords et fils trouvés" }

func (textsFR) DevicesHint() string {
	return "Toutes les caméras de cet ordinateur. Ajoute celles qui regardent la cible\u00a0; elle est ensuite calibrée. darts-o-cam distingue des caméras identiques par leur image de la cible, pas par le port USB\u00a0: les brancher sur d’autres ports n’est pas un problème."
}
func (textsFR) TakeNewImages() string { return "Prendre de nouvelles images" }
func (textsFR) WhichIsWhich() string {
	return "Laquelle est laquelle\u00a0? Place une main devant une caméra et prends de nouvelles images."
}
func (textsFR) NoDevices() string {
	return "Aucune caméra trouvée. La caméra est-elle branchée, et darts-o-cam a-t-il le droit de l’utiliser\u00a0?"
}
func (textsFR) ImageUnavailable(name string) string { return "Image de " + name + " (indisponible)" }
func (textsFR) OnBoardAs(name string) string        { return "sur la cible sous le nom " + name }
func (textsFR) AddDevice() string                   { return "Ajouter" }
func (textsFR) ErrAddCamera(err string) string {
	return "La caméra n’a pas pu être ajoutée\u00a0: " + err
}
func (textsFR) ErrDeviceInUse(camera string) string {
	return "Cette caméra est déjà sur une cible, sous le nom " + camera + "."
}

func (textsFR) Saved() string { return "Enregistré et appliqué." }
func (textsFR) ServerHint() string {
	return "Crée ta cible sur le serveur sous «\u00a0Cibles\u00a0» et crée un jeton de caméra. Les lancers détectés vont alors dans la partie en cours sur cette cible."
}
func (textsFR) Server() string      { return "Serveur" }
func (textsFR) CameraToken() string { return "Jeton de caméra" }
func (textsFR) Board() string       { return "Cible" }
func (textsFR) Boards() string      { return "Cibles" }
func (textsFR) BoardName() string   { return "Nom de la cible" }
func (textsFR) AddBoard() string    { return "Ajouter une cible" }
func (textsFR) RemoveBoard() string { return "Retirer la cible" }
func (textsFR) ErrBoardHasCameras(board string) string {
	return board + " a encore des caméras. Retire-les d’abord, puis la cible."
}
func (textsFR) ErrLastBoard() string { return "La dernière cible ne peut pas être retirée." }
func (textsFR) FrameSize() string    { return "Taille d’image souhaitée" }
func (textsFR) FrameSizeHint() string {
	return "Chaque caméra prend son propre mode le plus proche de cette taille\u00a0; la taille qu’elle fournit figure sur sa carte. Les caméras sont rouvertes pour cela. Un calibrage ne vaut que pour la taille dans laquelle il a été fait."
}
func (textsFR) FPS() string { return "Images par seconde" }
func (textsFR) FPSHint() string {
	return "La détection examine autant d’images par seconde\u00a0; plus réagit plus vite mais demande plus de puissance de calcul."
}
func (textsFR) Advanced() string { return "Détection (avancé)" }
func (textsFR) AdvancedHint() string {
	return "Les tailles sont en millimètres sur la cible\u00a0; darts-o-cam les convertit en pixels pour chaque caméra d’après sa résolution et sa distance. Les valeurs par défaut viennent d’une cible avec trois caméras en 1280 × 720."
}
func (textsFR) Defaults() string       { return "Valeurs par défaut" }
func (textsFR) Save() string           { return "Enregistrer" }
func (textsFR) ErrNoBoardName() string { return "Donne un nom à la cible." }
func (textsFR) ErrBoardNameTaken(name string) string {
	return "Une autre cible s’appelle déjà «\u00a0" + name + "\u00a0». Choisis un autre nom."
}
func (textsFR) ErrServerAddress() string {
	return "Saisis l’adresse du serveur avec http:// ou https://, par ex. http://192.168.1.10:3000."
}
func (textsFR) ErrFrameSettings() string {
	return "Choisis une taille d’image et de 1 à 60 images par seconde."
}
func (textsFR) ErrColorDifference() string {
	return "Les différences de couleur doivent être d’au moins 1."
}
func (textsFR) ErrWeakAboveStrong() string {
	return "La différence de couleur faible ne doit pas dépasser la différence de couleur."
}
func (textsFR) ErrDetectionSizes() string {
	return "Une taille de la détection des fléchettes est hors plage\u00a0: elles ne doivent pas être négatives, et longueur\u00a0: largeur doit être d’au moins 1."
}
func (textsFR) ErrTipShift(max string) string {
	return "La pointe peut être reculée d’au plus " + max + " mm."
}
func (textsFR) ErrMotionSettings() string {
	return "Un réglage de mouvement est hors plage\u00a0: ils doivent être supérieurs à 0, et «\u00a0Retrait à partir de\u00a0» supérieur à «\u00a0Mouvement à partir de\u00a0»."
}
func (textsFR) LengthToWidth() string { return "longueur\u00a0: largeur" }
func (textsFR) Frames() string        { return "images" }
func (textsFR) DiffThreshold() string { return "Différence de couleur" }
func (textsFR) DiffThresholdHint() string {
	return "À partir de cette différence, un pixel compte comme modifié."
}
func (textsFR) WeakThreshold() string { return "Différence de couleur faible" }
func (textsFR) WeakThresholdHint() string {
	return "Ne compte qu’à côté de pixels fortement modifiés\u00a0; conserve la fine pointe de la fléchette."
}
func (textsFR) Blur() string          { return "Flou" }
func (textsFR) BlurHint() string      { return "Rayon contre le bruit d’image." }
func (textsFR) MinArea() string       { return "Taille minimale de la fléchette" }
func (textsFR) MinAreaHint() string   { return "Les changements plus petits ne sont pas une fléchette." }
func (textsFR) MinSpeck() string      { return "Plus petite tache" }
func (textsFR) MinSpeckHint() string  { return "Les taches plus petites sont ignorées comme du bruit." }
func (textsFR) MinElongation() string { return "Allongement minimal" }
func (textsFR) MinElongationHint() string {
	return "La partie basse de la fléchette (ou la pièce entière) doit être au moins aussi allongée."
}
func (textsFR) Gap() string { return "Combler les trous" }
func (textsFR) GapHint() string {
	return "Les pièces séparées par des trous jusqu’à deux fois cette valeur comptent ensemble (fût en pointillé devant des zones noires)."
}
func (textsFR) AxisDistance() string { return "Distance à l’axe" }
func (textsFR) AxisDistanceHint() string {
	return "Les pièces aussi proches de l’axe de la fléchette lui appartiennent (par ex. l’empennage)."
}
func (textsFR) TipShift() string { return "Reculer la pointe" }
func (textsFR) TipShiftHint() string {
	return "La pointe trouvée est reculée de cette distance le long de la fléchette\u00a0: le changement dans l’image dépasse en général un peu la vraie pointe (ombre)."
}
func (textsFR) SampleStep() string { return "Mouvement\u00a0: distance des échantillons" }
func (textsFR) SampleStepHint() string {
	return "Pour détecter un mouvement, seuls des pixels aussi éloignés sont comparés."
}
func (textsFR) MotionThreshold() string { return "Mouvement\u00a0: différence de couleur" }
func (textsFR) MotionThresholdHint() string {
	return "À partir de cette différence, un échantillon compte comme déplacé."
}
func (textsFR) MotionArea() string { return "Mouvement à partir de" }
func (textsFR) MotionAreaHint() string {
	return "Il faut autant de changement pour que la cible compte comme en mouvement."
}
func (textsFR) StableFrames() string { return "Images stables" }
func (textsFR) StableFramesHint() string {
	return "Autant d’images sans mouvement avant que le changement soit évalué."
}
func (textsFR) TakeoutArea() string { return "Retrait à partir de" }
func (textsFR) TakeoutAreaHint() string {
	return "Si davantage de choses changent, il s’agissait d’une main ou de fléchettes retirées."
}

func (textsFR) TraceTitle() string { return "Détection en détail" }
func (textsFR) TraceHint() string {
	return "Recalculée à partir des images enregistrées, avec le calibrage et les réglages actuels\u00a0; les fléchettes précédentes de la volée sont elles aussi détectées à nouveau. Clique sur une image pour la voir en taille réelle."
}
func (textsFR) LegendSeed() string      { return "fût et pointe" }
func (textsFR) LegendArea() string      { return "reste de la fléchette (par ex. empennage)" }
func (textsFR) LegendPiece() string     { return "pièce modifiée, pas la fléchette" }
func (textsFR) LegendChanged() string   { return "tache modifiée" }
func (textsFR) LegendEarlier() string   { return "fléchettes précédentes" }
func (textsFR) LegendFirstAxis() string { return "axe de la moitié basse" }
func (textsFR) LegendAxis() string      { return "axe près de la pointe" }
func (textsFR) LegendTipEnd() string    { return "extrémité dont la pointe est moyennée" }
func (textsFR) LegendTip() string       { return "pointe" }
func (textsFR) TraceChanged(pixels, pieces int) string {
	return strconv.Itoa(pixels) + " pixels modifiés, " + strconv.Itoa(pieces) + " " + pluralFR(pieces, "pièce", "pièces")
}
func (textsFR) TraceDart(seed, area int, elongation string) string {
	return "fût et pointe " + strconv.Itoa(seed) + " px (longueur\u00a0: largeur " + elongation + "), fléchette entière " + strconv.Itoa(area) + " px"
}
func (textsFR) TraceRetried() string {
	return "pas en forme de fléchette au début\u00a0: recalculé sans les fléchettes précédentes"
}
func (textsFR) TraceNoDart(err string) string { return "pas de fléchette\u00a0: " + err }
func (textsFR) Zoom() string                  { return "Zoom" }
func (textsFR) WholeImage() string            { return "Image entière" }
