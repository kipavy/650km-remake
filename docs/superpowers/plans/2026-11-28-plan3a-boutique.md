# Plan 3a — Boutique à monnaie fictive : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development. Steps use checkbox (`- [ ]`) syntax.

**Goal :** reconstituer la boutique de 650km avec des « points boutique » fictifs :
- un catalogue tiré de la recherche ;
- une allocation quotidienne gratuite ;
- des dons faciles par l'admin (à un joueur ou à tous) ;
- l'add-on « Réveil des Anciens » (Journal des Anciens) offert à tous.

**Spec :** `docs/superpowers/specs/2026-11-21-650km-remake-design.md` §2 bis.
**Recherche :** `docs/research/2026-11-27-boutique.md`.

## Global Constraints

- Mêmes contraintes que les plans 1 et 2 :
  - provenance obligatoire, YAML strict ;
  - clone, `Advance`, puis commit, avec un état inchangé en cas de refus ;
  - horloge et RNG injectés ;
  - CSRF et listes de champs autorisés stricts ;
  - textes en français ;
  - `Repair` au chargement ;
  - champs d'état `omitempty`.
- **Aucun paiement réel, sous aucune forme.** Pas de lien vers Allopass, Optelo, PayPal ou Indiegogo, et pas de texte d'achat en euros.
- Le catalogue est un fichier **écrit à la main**, `data/shop.yaml` (il n'est pas extrait du wiki). Chaque ligne porte `source` (`wiki`, `forum` ou `guess`) et une note de provenance. `content.Validate` vérifie que les objets existent.

## Review Focus

1. **Achat** : il échoue si les points sont insuffisants, si la quantité est ≤ 0 ou trop grande, ou si la ligne est inconnue ou retirée. Dans tous ces cas, l'état reste inchangé, et un débordement d'entier est impossible (on divise au lieu de multiplier).
2. **Allocation quotidienne** : elle est versée une fois par date de Paris, elle est plafonnée, et elle ne se cumule pas après une longue absence au-delà du plafond.
3. **Dons admin** : ils sont réservés aux admins (GET et POST), protégés par CSRF, avec un montant borné. Un don « à tous » ne doit pas casser la sérialisation : chaque joueur est traité sous son propre verrou.

---

### Task 1 : catalogue et modèle

**Files :** `internal/content` (types `ShopEntry`, chargement, validation) ; `data/shop.yaml` (nouveau, écrit à la main) ; `data/items.yaml` via l'extracteur seulement si un objet du catalogue manque (sinon la ligne est écartée et notée).

**Interfaces :**
- `type ShopEntry struct { ID, Name string; Section string; Price int; Items map[string]int; Retired bool; Source, Note string }`.
- `Content.Shop []ShopEntry`, dans l'ordre du fichier.
- Le fichier `data/shop.yaml` est facultatif pour `Load` (pas de fichier, pas de boutique).
- `Validate` exige : un id unique, `Price ≥ 1`, des `Items` non vides dont chaque id est un objet ou une ressource connue, et une `Source`.

**Contenu de `data/shop.yaml` :**
- **Lignes à prix connu** (recherche §1.1) :
  - graines de guarana : 200 points, 5 graines ;
  - arbuste à guarana : 6000 points ;
  - souvenir du printemps : 300 points, s'il existe en objet ;
  - cadeau de la Saint-Valentin : 150 points, s'il existe en objet.
- **Lignes `guess`** pour les objets de boutique sans prix connu, avec des prix cohérents (documentés dans `Note`) :
  - sachet de thé (lot de 3) ;
  - pet de lapin ;
  - les 9 lots d'équipement, vendus comme un ensemble d'objets dont les composants existent dans `items.yaml`.
- **Journal des Anciens** : il n'est pas vendu (il est offert à tous, voir Task 2).
- **Sections** reprises du Grimoire (recherche §4).

- [ ] Tests :
  - chargement et validation sur de vraies données ;
  - erreurs : objet inconnu, prix 0, id dupliqué, source absente ;
  - le fichier absent est accepté.
- [ ] Commit `feat(content): catalogue de la boutique`.

### Task 2 : points boutique, allocation, achat, dons, add-on offert

**Files :** `internal/game/shop.go` ; `state.go` ; `repair.go` ; `internal/config` (`shop.daily`, `shop.cap`, `shop.grant_max`) ; `internal/store` (aide pour le don à tous) ; tests.

**Règles :**
- `State.ShopPoints int` (`omitempty`).
- **Allocation** : à chaque `Advance`, pour chaque date de Paris franchie, +`shop.daily` points, plafonné à `shop.cap`. Valeurs par défaut : 50 et 500 (`guess`, recherche §5). Pas de rattrapage au-delà du plafond.
- **Achat** : `Buy(s, c, cfg, entryID string, n int, now) (Result, error)`, selon le schéma de commit.
  - Refus : ligne inconnue ou retirée ; `n < 1` ; `n > MaxCraft` ; `n > ShopPoints/Price` (contrôle par division).
  - Effets : les points sont débités et les objets crédités × n. Le message en français reprend le nom.
- **Don admin** : `Grant(s *State, points int)`, borné à `[1, shop.grant_max]` (défaut 10000). Côté store :
  - `GrantShopPoints(uid int64, points int) error` passe par `WithPlayer` ;
  - `GrantShopPointsAll(points int) (int, error)` itère sur les joueurs, chacun sous `WithPlayer`, et renvoie le nombre de joueurs crédités ;
  - le plafond de l'allocation ne s'applique pas aux dons.
- **Add-on offert** : `Repair` et la création d'état donnent un `journal_des_anciens` aux joueurs qui n'en ont pas. Ses effets relèvent du plan 4. À noter dans `data/CHANGES.md`.

- [ ] Tests :
  - allocation sur 3 jours, avec plafond, absence de 30 jours et changement d'heure ;
  - refus d'achat (état inchangé), dont `n` énorme ;
  - achat d'un lot ;
  - don borné ;
  - don à tous sur 3 joueurs, en concurrence avec une action d'un joueur (les actions restent sérialisées) ;
  - add-on donné une seule fois.
- [ ] Commit `feat(game): points boutique, achats, dons et add-on offert`.

### Task 3 : pages Boutique et administration

**Files :** `internal/web` : `GET /jeu/boutique.html`, `POST /jeu/boutique.html` (champs `entree` et `n`) ; lien « Boutique » dans le menu de gauche (il existait dans l'original) ; page admin : formulaire « Donner des points boutique » (sélecteur joueur ou « Tous les joueurs », montant), et solde de chaque joueur dans la liste ; gabarits.

**Règles :**
- La page boutique montre :
  - le solde « Vous avez N points boutique » ;
  - les sections et les lignes : image, nom, contenu, prix, quantité, bouton « Acheter » ;
  - l'heure de la prochaine allocation ;
  - aucun texte ni lien de paiement.
- Les lignes retirées ne s'affichent pas.
- Mise en page : les classes du CSS d'origine si elles existent (chercher `boutique` et `bonux` dans `style.css`). Sinon, la structure `.inventaire-bloc` de l'inventaire, avec un commentaire « guess ».

- [ ] Tests :
  - la page s'affiche avec le solde ;
  - achat par POST, puis flash et inventaire à jour ;
  - formulaire forgé refusé (champ en trop, `n` négatif) ;
  - admin : un don à un joueur puis à tous met à jour les soldes ;
  - un non-admin reçoit 403 sur le GET comme sur le POST ;
  - un POST sans CSRF reçoit 403.
- [ ] Capture d'écran de la boutique et de l'admin. Commit `feat(web): boutique et dons de points`.
