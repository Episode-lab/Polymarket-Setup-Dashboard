# Polymarket Setup Dashboard — journal des modifications

[English](CHANGELOG.md) · [Русский](CHANGELOG.ru.md) · [Українська](CHANGELOG.uk.md) · [Deutsch](CHANGELOG.de.md) · **Français** · [Türkçe](CHANGELOG.tr.md) · [Español](CHANGELOG.es.md)

## 2.1.0 — 2026-12-24

Corrections du graphique et de la disposition sur téléphone.

- **Pas de ligne à travers les pauses de données :** si une source n'envoie rien pendant plus de 6 s (ou deux pas du graphique, si c'est plus long), le graphique laisse un trou. Avant, il traçait une ligne diagonale droite à travers la pause.
- **Rattrapage après la veille :** quand l'onglet revient après plus de 5 s masqué, ou que la connexion en direct revient après plus de 5 s de coupure, la page recharge l'historique et redessine le graphique. Avant, le graphique faisait un saut après le verrouillage de l'écran du téléphone.
- **Téléphone : défilement de la page et échelle des prix.** Un balayage vertical sur le graphique fait défiler la page. L'échelle des prix est limitée à ±$500 autour du TWAP ; un double toucher rétablit l'échelle automatique.
- **Téléphone : barre du haut sur une ligne :** le logo, les boutons de période, Live et les réglages tiennent sur une seule ligne à 360–412 px.
- **Boutons 1H et 1D :** affichés mais désactivés. Ces périodes demandent un long historique de prix et viendront plus tard.
- **Ligne price to beat plus facile à voir :** 2 px, longs tirets, fort contraste sur les zones vertes et rouges. Settings → Strike line colour : Contrast (par défaut), Amber, Soft.
- **Problème connu :** le flux OKX peut s'interrompre jusqu'à quelques minutes. Le graphique montre ces pauses comme des trous.

## 2.0 — nouveautés par rapport à la 1.x

La v2 est une nouvelle disposition (blocs activables et désactivables, glisser et redimensionner, profils de disposition conservés sur le serveur), pour l'analyse uniquement.
Elle garde les sources de données de la v1 (moteur pricechart) et ajoute :
- une barre du haut comme sur polymarket.com : titre du round et plage horaire, price to beat, TWAP actuel sur 60 s avec Δ, Up/Down, signal, minuteur du round ;
- le graphique du round avec lignes des bourses ou bougies, zones 5/15/60, ligne price to beat, pastilles des rounds (rounds passés avec leur issue) ;
- des blocs : Prices, Flow (futures perpétuels), Signals, carnet d'ordres Polymarket, carnets d'ordres des bourses ;
- l'état de la connexion dans la barre du haut (vous, Bybit, Binance, OKX, Polymarket) ;
- un commutateur 5M / 15M.

Les fonctions de la v2 en détail (nouveautés par rapport à la v1) :
- **Zones de support / résistance 5 / 15 / 60 :** niveaux issus des barres de 5 s, 15 s et 1 min d'une bourse de référence (Bybit, Binance ou OKX, choisie dans Settings). Chaque pas a son propre bouton sur le graphique : zones + étiquettes → zones seules → désactivé. Le pas le plus élevé est dessiné plus fort.
- **Carnet d'ordres Polymarket** (bloc) : le carnet du token UP ou DOWN du round en cours (boutons Up / Down).
- **Carnet d'ordres de la bourse · perp** (bloc) : Bybit, Binance, OKX ou All (trois carnets additionnés, chacun ramené au prix médian commun) ; pas de prix $0.1 / $1 / $5 / $10.
- **Bloc Signals :** une ligne par signal — source, ▲ UP / ▼ DOWN, prix du token Polymarket au moment du signal, heure, résultat officiel (✓ juste, ✗ faux, … round non terminé). Boutons de filtre par source dans l'en-tête du bloc : TWAP 60s, Bybit, Binance, OKX (aussi dans Settings). Le cadre « Signal · next round » de la barre du haut montre le dernier appel avec son win rate.
- **Options du graphique :** lignes des bourses activées ou désactivées par bourse, mode bougies (une bourse, pas de 1 s à 1 min), remplissage du TWAP, grille.
- **Disposition :** chaque bloc peut être activé ou désactivé, déplacé par son en-tête et redimensionné par le coin ; 3 profils de disposition conservés sur le serveur (ordinateur et téléphone) ; téléphone : une colonne dans un ordre fixe.
- **Thème :** System / Light / Dark.

## 2026-12-23

### Dashboard v2 (`index.html`)
- **Fuseau horaire :** plage du round, axe du graphique et infobulles en ET (America/New_York), comme Polymarket (« December 23, 9:40 AM – 9:45 AM ET »). C'était l'heure locale du navigateur.
- **Minuteur du round :** secondes entières arrondies à la valeur supérieure, comme Polymarket ; recalculé à partir de l'horloge système à chaque image (plus un repli de 200 ms pour les onglets masqués). C'était un intervalle de 1 s qui prenait jusqu'à ~2 s de retard sur une page chargée et affichait 1 s de moins.
- **Barre du haut fixe :** la barre du marché reste collée sous la barre du haut ; les valeurs ont une largeur fixe, donc les blocs ne sautent plus quand une valeur change de longueur (0.1¢ → 100.0¢, WAIT → ▼ DOWN).
- **Up/Down :** le meilleur ask en direct du WebSocket du moteur est la source principale (frais ≤ 3 s, round en cours uniquement) ; le carnet REST interrogé sert seulement de repli. Raison : le carnet REST avait du retard (31¢ affichés alors que Polymarket affichait 6¢).
- **Thème :** Settings → Theme : System / Light / Dark. Toutes les couleurs sont passées en variables CSS. Un changement s'applique sur place en ~20 ms (les couleurs du graphique et des séries sont relues), sans recharger la page ; l'option System suit le changement du système en direct. Forçage pour les tests : `?theme=light|dark|auto`.
- **Adaptation à l'écran :** pas de débordement horizontal de 360 à 1440 px. 769–1280 px : noms de sources courts dans la barre du haut, valeurs plus petites dans la barre du marché ; ≤ 900 px : la barre du haut passe à la ligne ; ≤ 768 px : l'en-tête du graphique masque son titre, les boutons de zone ne passent pas à la ligne.
- **Avertissement (pied de page) :** texte complet — analyse uniquement, pas un conseil financier ; les données peuvent être en retard ou fausses ; risque élevé de perte, à utiliser uniquement là où c'est légal ; aucun lien avec Polymarket, Chainlink, Pyth, Binance, Bybit, OKX.
- **Price to beat sur le graphique :** un segment en tirets par round, du début à la fin du round (une série séparée par round, 30 derniers rounds). Pas de jonction verticale entre les rounds, pas de ligne sur toute la largeur vers la gauche ; le segment du round en cours se termine à la fin du round et porte l'étiquette « Price to beat ».
- **Chargement plus rapide (~3 s au lieu de 10–20 s, la page n'est plus « ne répond pas ») :** pendant le démarrage, les points vont seulement dans des tampons ; le graphique est dessiné une seule fois à la fin. La coupe du tampon ne décale plus un tableau de 40 000 éléments à chaque point. Cela accélère aussi l'application d'un profil, le changement de période et Reset layout (ils rechargent toujours).
- **Bloc Signals : une colonne.** Un signal par ligne, le plus récent en haut, défilement vertical ; les champs sont alignés. Pastilles plus petites (26 px, texte de 12 px). Téléphone : le bloc fait 8 lignes de haut par défaut ; sa hauteur se change par le coin (toujours visible sur les écrans tactiles) et est conservée par téléphone.
- **Temps de connexion derrière le bouton Live :** la barre du haut affiche seulement « Live » ; un clic ouvre une petite liste (You, Bybit, Binance, OKX, Polymarket, ms) ; un clic à l'extérieur la ferme. Cela libère la barre du haut ; sur téléphone, la barre tient de nouveau sur une ligne.

### Moteur (pricechart)
- **Up/Down à chaque `price_change` :** meilleur ask pris à chaque `price_change` incrémental (et `best_bid_ask`) des tokens du round en cours ; seuls les changements sont envoyés, plus un keep-alive de 1 s. Avant, seuls les instantanés complets `book` étaient utilisés, donc Up/Down se figeait entre deux. Fait pour 5m (`main.go`) et 15m (`fifteen.go`).
- **Changement de round exactement à la limite :** les tokens du round suivant sont abonnés à l'avance ; un minuteur de 100 ms les active à la limite. Avant, le retard pouvait atteindre 10 s. Les rounds terminés que Gamma liste encore juste après la limite sont ignorés.
- **Pas de reconnexion au début du round :** le réabonnement (qui reconnecte le socket, 1–5 s sans données) attend 60 s après le début du round, sauf si les tokens du round en cours ont changé.
- **Watchdog d'inactivité 60 s → 10 s** pour le socket de marché Polymarket (5m et 15m).
- `go vet`, `go test ./cmd/pricechart` : réussis. Fichiers formatés avec `gofmt`.

> **À propos de la traduction.** Cette page a été traduite par un modèle d'IA et peut contenir des erreurs. Si vous remarquez une erreur, écrivez à epiai.lab@gmail.com ou [ouvrez un ticket sur GitHub](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) en indiquant l'endroit concerné.
