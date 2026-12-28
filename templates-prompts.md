# Templates de prompts pour le code

## Générer une fonction
En [langage + version], sans bibliothèque externe, écris une fonction [nom]
qui [ce qu'elle fait].
Entrées : [types et exemples]. Sortie : [type et exemple].
Cas à gérer : [liste vide, valeur négative, ...].
Ajoute un commentaire de documentation et un test.

## Expliquer du code
Explique ce code ligne par ligne à un étudiant de première année en informatique.
Puis résume en 3 phrases ce qu'il fait, et donne un exemple d'entrée et de sortie.
[code]

## Convertir d'un langage à un autre
Convertis ce code [langage A] en [langage B] idiomatique.
Garde le même comportement et les mêmes noms quand c'est possible.
Signale chaque différence de comportement entre les deux langages.
[code]

## Documenter
Ajoute des [commentaires de doc Go / docstrings Python] à chaque fonction de ce code,
sans modifier le code. Puis écris un README court : but, installation, exemple.
[code]

## Refactorer
Refactorise ce code pour le rendre plus lisible, sans changer son comportement.
Liste chaque changement et pourquoi.
[code]

## Débugger
Ce code [langage] devrait [résultat attendu] mais [résultat obtenu].
Message d'erreur complet : [erreur]
Explique d'abord la cause, puis propose la correction minimale.
[code]

## Raisonner par étapes
Avant d'écrire du code : 1. liste les cas limites, 2. propose l'algorithme
en pseudo-code, 3. attends ma validation. Ensuite seulement, écris le code.
