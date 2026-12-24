# Polymarket Setup Dashboard 2.1 : rounds BTC Up or Down avec carnets d'ordres, bougies et zones de support et de résistance

[![Demo](https://img.shields.io/badge/demo-frozen%20snapshot-blue)](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)
![Version](https://img.shields.io/badge/version-2.1-orange)
![Status](https://img.shields.io/badge/status-research%20project-informational)
![Stack](https://img.shields.io/badge/stack-Go%20%2B%20HTML%20%2B%20JS-lightgrey)
![Orders](https://img.shields.io/badge/places%20orders-no-success)
![Price](https://img.shields.io/badge/price-nothing%20is%20sold-success)

[English](README.md) · [Русский](README.ru.md) · [Українська](README.uk.md) · [Deutsch](README.de.md) · **Français** · [Türkçe](README.tr.md) · [Español](README.es.md)

[Journal des modifications](CHANGELOG.fr.md) · [Démo](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)

**Polymarket Setup Dashboard** est un écran d'analyse pour les rounds de 5 minutes « Up or Down » de Polymarket Bitcoin. Une seule page affiche le round (price to beat — le prix de référence, temps restant, prix Up et Down), le prix du BTC sur Bybit, Binance et OKX en lignes ou en bougies, des zones de support et de résistance, le carnet d'ordres Polymarket, les carnets d'ordres des futures perpétuels de trois bourses, des jauges de flux et un journal des signaux de direction avec leurs résultats.

**Il ne fait qu'afficher des données. Il ne place pas d'ordres, ne détient aucune clé d'un compte et ne trade pas.**

> **Avertissement.** Ceci est un **projet de recherche**. **Rien n'est vendu ici :** pas d'abonnements, pas de fonctions payantes, pas de paiements, pas de signaux de trading en tant que service. Le tableau de bord est uniquement analytique et ne constitue ni un conseil financier, ni une offre, ni une recommandation d'acheter, de vendre ou de trader. Les signaux et les taux de réussite (win rate) décrivent le passé et ne prédisent pas les résultats. Les données peuvent être retardées, incomplètes ou erronées. Les marchés de prédiction comportent un risque élevé de perte et sont restreints dans certains pays : utilisez-les uniquement là où c'est légal pour vous. Aucune affiliation ni approbation de la part de Polymarket, Chainlink, Pyth, Binance, Bybit, OKX ou TradingView. Les noms servent uniquement à identifier les sources de données. Les marques appartiennent à leurs propriétaires.

**Thème sombre, avec la zone 60**

![Polymarket Setup Dashboard 2.1, thème sombre : bougies, zones de support et de résistance, carnet d'ordres Polymarket et carnet d'ordres de la bourse](assets/v2-desktop-dark.png)

**Thème clair**

![Polymarket Setup Dashboard 2.1, thème clair : bougies Bybit, carnets d'ordres, signaux](assets/v2-desktop-light.png)

D'autres captures d'écran (téléphone, clair et sombre) se trouvent dans [Captures d'écran](#captures-décran).

## Sommaire

- [Démo](#démo)
- [Quoi de neuf dans la 2.1](#quoi-de-neuf-dans-la-21)
- [Quoi de neuf dans la 2.0](#quoi-de-neuf-dans-la-20)
- [Blocs](#blocs)
- [Captures d'écran](#captures-décran)
- [Paramètres](#paramètres)
- [Partie ouverte et partie fermée](#partie-ouverte-et-partie-fermée)
- [Technologie](#technologie)
- [Note sur les données](#note-sur-les-données)
- [Statut du projet et mentions légales](#statut-du-projet-et-mentions-légales)
- [Recherche de co-développeurs](#recherche-de-co-développeurs)
- [Exécution en local](#exécution-en-local)

## Démo

Ouvrez la [page de démo](https://episode-lab.github.io/Polymarket-Setup-Dashboard/). C'est un **instantané figé** enregistré le 2026-12-23 à 15:32 UTC. Il n'est pas en direct : l'horloge, les prix et les carnets d'ordres ne bougent pas. Les commandes fonctionnent : activer et désactiver les blocs, glisser et redimensionner, bougies, zones, côté du carnet d'ordres et pas de prix, thème. Les chiffres de la page (par exemple les signaux réussis et le win rate) sont des valeurs de cet instant, pas un historique de performance. L'instantané couvre les rounds de 5 minutes.

## Quoi de neuf dans la 2.1

La version 2.1 corrige le graphique et la disposition sur téléphone.

| Nouveau dans la 2.1 | Ce que cela fait |
|---|---|
| Pas de ligne à travers les pauses de données | Si une source n'envoie rien pendant plus de 6 s, le graphique laisse un trou au lieu d'une ligne diagonale. |
| Rattrapage après la veille | Si l'onglet était masqué ou la connexion coupée pendant plus de 5 s, la page recharge l'historique. Plus de saut après le verrouillage de l'écran du téléphone. |
| Défilement et échelle des prix sur téléphone | Un balayage vertical sur le graphique fait défiler la page. L'échelle des prix est limitée à ±$500 autour du TWAP ; un double toucher rétablit l'échelle automatique. |
| Barre du haut sur téléphone | Le logo, les boutons de période, Live et les réglages tiennent sur une seule ligne. |
| Boutons 1H et 1D | Affichés mais désactivés pour l'instant : ces périodes demandent un long historique de prix. |
| Ligne price to beat | Plus épaisse et plus facile à voir sur les zones vertes et rouges. Couleur dans Settings : Contrast, Amber ou Soft. |

La liste complète des changements se trouve dans le [journal des modifications](CHANGELOG.fr.md).

## Quoi de neuf dans la 2.0

La version 2.0 est une nouvelle page. La version 1 avait un seul graphique avec des tuiles. La version 2.0 est un ensemble de blocs que vous organisez vous-même.

| Nouveau dans la 2.0 | Ce que cela fait |
|---|---|
| Round shelf (barre du round) | Titre du round et plage horaire en ET, price to beat, TWAP actuel sur 60 secondes avec l'écart, prix Up et Down, le signal pour le round suivant, minuteur du round. La barre reste en place pendant le défilement |
| Candles (bougies) | Le graphique affiche les lignes des bourses ou les bougies d'une seule bourse. Pas des bougies : de 1 seconde à 1 minute |
| Zones de support et de résistance 5 / 15 / 60 | Niveaux issus des barres de 5 secondes, de 15 secondes et de 1 minute d'une bourse de référence. Chaque pas a son propre bouton : zones avec étiquettes, zones seules, désactivé. Un pas plus élevé est dessiné plus fort |
| Carnet d'ordres Polymarket | Le carnet du token Up ou Down du round en cours : prix en cents, parts, total |
| Carnet d'ordres de la bourse (futures perpétuels) | Bybit, Binance, OKX, ou les trois additionnés en un seul carnet. Pas de prix : $0.1, $1, $5 ou $10 |
| Signals block (bloc des signaux) | Une ligne par signal : source, Up ou Down, le prix du token Polymarket à ce moment, l'heure et le résultat officiel du round |
| Configuration par bourse | Chaque bourse est activée séparément : sa ligne sur le graphique, ses signaux, ses bougies, ses zones, son carnet d'ordres. Utilisez uniquement la bourse en laquelle vous avez confiance pour votre analyse |
| Round pills (pastilles des rounds) | Les rounds passés sous le graphique avec leur issue |
| Layout (disposition) | Chaque bloc peut être activé ou désactivé, déplacé et redimensionné. Trois profils de disposition sont conservés sur le backend. Sur un téléphone, les blocs s'empilent en une colonne |
| Themes (thèmes) | System, Light et Dark. Le changement s'applique tout de suite, sans recharger la page |
| État de la connexion | Temps aller-retour vers Bybit, Binance, OKX et Polymarket derrière le bouton Live |
| Chargement plus rapide | Au démarrage, les points vont dans des tampons et le graphique est dessiné une seule fois à la fin |

La liste complète des changements se trouve dans le [journal des modifications](CHANGELOG.fr.md).

## Blocs

| Bloc | Ce qu'il affiche |
|---|---|
| Round shelf (barre du round) | Price to beat, TWAP actuel 60 s, Up / Down en cents avec bid et ask, signal pour le round suivant, temps restant |
| Round chart (graphique du round) | Lignes des bourses ou bougies, ligne TWAP avec remplissage, segment de price to beat par round, limites des rounds, zones 5 / 15 / 60 |
| Prices (prix) | TWAP 60 s et dernier prix de Bybit, Binance et OKX. Par bourse : signal actuel, signaux réussis sur le total, win rate |
| Flow · perp futures (flux · futures perpétuels) | Intensité du flux de volume, percentile de climax (volume), percentile de climax (delta), puissance agrégée |
| Signals (signaux) | Journal des signaux de direction avec le prix du token au moment du signal et le résultat : juste, faux, ou round non terminé |
| Polymarket book (carnet Polymarket) | Asks et bids du token Up ou Down du round en cours, spread, prix médian |
| Exchange book · perp (carnet de la bourse · perpétuels) | Asks et bids des futures perpétuels BTC sur une bourse ou sur les trois, avec une barre de part par bourse |

## Captures d'écran

Thème clair, bougies :

![Polymarket Setup Dashboard 2.1, thème clair : bougies Bybit, carnets d'ordres, signaux](assets/v2-desktop-light.png)

Téléphone, thème clair et sombre (page entière) :

| Clair | Sombre, avec la zone 60 |
|---|---|
| <img src="assets/v2-mobile-light.png" width="300" alt="Polymarket Setup Dashboard 2.1 sur un téléphone, thème clair"> | <img src="assets/v2-mobile-dark.png" width="300" alt="Polymarket Setup Dashboard 2.1 sur un téléphone, thème sombre, zone 60"> |

## Paramètres

Ouvrez Settings (paramètres) avec le bouton en forme d'engrenage.

| Paramètre | Choix |
|---|---|
| Blocks (blocs) | Round chart, Prices, Flow gauges, Polymarket book, Exchange book, Signals : chacun activé ou désactivé |
| Chart lines (lignes du graphique) | Bybit, Binance, OKX : chacune activée ou désactivée |
| Candles (bougies) | Bourse (Bybit, Binance ou OKX) et pas |
| Zones (zones) | Bourse de référence pour les zones ; boutons de pas 5 / 15 / 60 sur le graphique |
| Signal sources (sources des signaux) | TWAP 60s, Bybit, Binance, OKX : chacune activée ou désactivée |
| Chart look (apparence du graphique) | TWAP fill, grid |
| Layout profiles (profils de disposition) | Enregistrer et appliquer trois dispositions (nécessite le backend ; absent de la démo figée) |
| Theme (thème) | System, Light, Dark |

## Partie ouverte et partie fermée

- **Ouvert dans ce dépôt :** la page du tableau de bord ([`index.html`](index.html)), les données enregistrées pour la démo figée ([`data/v2/`](data/v2/)), les captures d'écran et la fenêtre TWAP en Go dans [`core/`](core/).
- **Fermé :** le backend qui collecte les flux des bourses et de Polymarket, et la logique des signaux. Ils se trouvent dans un dépôt privé.

La page de ce dépôt fonctionne comme une démo figée. Un petit script en haut de `index.html` répond à ses requêtes à partir des fichiers enregistrés. Pour des données en direct, la page a besoin d'un backend avec les mêmes endpoints.

## Technologie

| Partie | Langage et outils | Où |
|---|---|---|
| Moteur backend : flux de prix, flux de marché Polymarket, carnets d'ordres, signaux | **Go** (clients WebSocket et HTTP) | Dépôt privé |
| Fenêtre TWAP | **Go**, bibliothèque standard uniquement, avec des tests | [`core/`](core/) |
| Page du tableau de bord | **HTML et JavaScript**, un seul fichier | [`index.html`](index.html) |
| Graphiques | [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0) | CDN |
| Disposition des blocs | [Gridstack](https://github.com/gridstack/gridstack.js) (MIT) | CDN |

## Note sur les données

- Les lignes des bourses, les bougies et les carnets d'ordres sont des données de futures perpétuels BTC-USDT de Bybit, Binance et OKX.
- La ligne TWAP est notre propre moyenne pondérée dans le temps sur 60 secondes du prix Pyth BTC/USD. Polymarket règle les rounds sur Chainlink BTC/USD, donc les valeurs peuvent différer de quelques dollars.
- Le price to beat et les résultats des rounds proviennent de Polymarket.
- Les prix Up et Down sont le meilleur ask de chaque token du round en cours.
- Le win rate affiché sur la page est la part des signaux dont la direction correspondait au résultat du round. Ce n'est pas un profit : il n'inclut ni le prix du token ni les frais.

## Statut du projet et mentions légales

- **Projet de recherche.** Nous étudions comment le prix du BTC sur les bourses et le prix du round Polymarket évoluent ensemble. Le tableau de bord est notre outil de recherche.
- **Rien n'est vendu.** Ce dépôt n'a ni offre payante, ni abonnement, ni formulaire de paiement. La démo est gratuite et ne nécessite aucun compte.
- **Aucun trading.** Le tableau de bord n'a aucune fonction d'ordre et ne demande jamais de clés de portefeuille ni de clés de bourse.
- **Aucun service public en direct.** La page publique est un instantané figé. Nous n'exploitons pas de site public avec des données de bourse en direct.
- **Votre propre responsabilité.** Si vous connectez la page à des données en direct, vous devez respecter les conditions de chaque source de données et la loi de votre pays.

## Recherche de co-développeurs

Nous cherchons des personnes qui souhaitent développer ce tableau de bord avec nous : backend Go, qualité des données, front end, design, tests. Écrivez à [epiai.lab@gmail.com](mailto:epiai.lab@gmail.com) ou ouvrez une issue.

## Exécution en local

```bash
git clone https://github.com/Episode-lab/Polymarket-Setup-Dashboard.git
cd Polymarket-Setup-Dashboard
python3 -m http.server 8000
# open http://127.0.0.1:8000
```

La page charge les polices, la bibliothèque de graphiques et la bibliothèque de disposition depuis des CDN publics, donc vous avez besoin d'un accès à Internet.

## Crédits

Graphiques : [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0). Disposition : [Gridstack](https://github.com/gridstack/gridstack.js) (MIT). Les deux sont chargées depuis unpkg.

*Mots-clés : tableau de bord Polymarket, Polymarket BTC Up or Down, rounds de 5 minutes Polymarket, carnet d'ordres Polymarket, price to beat, carnet d'ordres BTC Bybit Binance OKX, zones de support et de résistance, bougies, TWAP, analyse des marchés de prédiction.*

> **À propos de la traduction.** Cette page a été traduite par un modèle d'IA et peut contenir des erreurs. Si vous remarquez une erreur, écrivez à epiai.lab@gmail.com ou [ouvrez un ticket sur GitHub](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) en indiquant l'endroit concerné.
