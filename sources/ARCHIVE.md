# Archive 650km (préservation)

Archivage du jeu 650km (Dekronia Studio), autorisé par le créateur (Discord) à des fins de préservation.
Site source : https://650km.nemopointisland.com (« 650km rétro », SWF d'origine servis via Ruffle).

## Contenu
- `site/` — miroir des pages publiques + assets (CSS, SWF, images d'interface). `_manifest.tsv` = statut/taille/type de chaque URL.
- `wiki/` — dump complet du wiki Fandom 650km : `pages/<namespace>/*.wiki` (wikitext + `.meta.json`), `html/` (rendu des 100 articles), `images/` (2281 fichiers originaux), `images.json`, `titles.json`, `siteinfo.json`.
- `decompiled/` — sortie JPEXS des SWF (scripts AS1/2, images, formes, sons, polices).
- `raw/` — premiers téléchargements manuels.
- `forum/` — ancien forum SMF (forum.650km.com, 2007-2019) récupéré depuis la Wayback Machine (`wayback/cdx_forum_650km_com___.txt`), converti en texte par `go run ./cmd/extract-forum` : un fichier `<topic>.txt` par sujet (2 607 sujets, 133 797 messages), `index.tsv` (messages, captures, dates, sous-forum, titre). Les captures d'un même sujet (pages, `.msg`, variantes `PHPSESSID`, `printpage`) sont fusionnées sans doublon. Seuls le pseudo et le rang de l'auteur sont gardés (ni profil, ni signature, ni avatar), les adresses e-mail sont masquées. Le HTML brut (545 Mo, avatars compris) reste hors dépôt dans `/srv/650km/archive/forum/`. Citation : `forum:<topic>.<N>` = message `#N` de `forum/<topic>.txt`.
- `scripts/` — `crawl-site.mjs` (miroir, accepte un cookie de session en 2e argument), `wiki-dump.mjs`.
- `tools/` — JRE x64 + JPEXS portables (rien d'installé sur le système ; supprimer le dossier suffit).

## Décompiler un SWF
```
tools/jre/<jdk>/bin/java.exe -jar tools/ffdec/ffdec-cli.jar -export script,image,shape,sound,text,font,binaryData decompiled/<nom> <fichier.swf>
```

## Constats
- Serveur Java (Spring Security/Acegi, `j_security_check`) : la logique du jeu est côté serveur, non présente dans les SWF.
- SWF publics (accueil, header, heure) = décoratifs.
- Pages de jeu accessibles seulement connecté → à archiver avec un compte.
