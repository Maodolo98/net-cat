# Chat TCP en Go

Ce projet implémente un simple chat TCP en utilisant le langage de programmation Go. Le serveur et les clients peuvent se connecter via le protocole TCP pour échanger des messages.

## Fonctionnalités

- Connexion TCP entre le serveur et plusieurs clients (relation de 1 à plusieurs).
- Les clients doivent être identifiés par un nom.
- Contrôle de la quantité de connexions (jusqu'à 10 connexions).
- Envoie et réception de messages entre les clients.
- Affichage de l'heure et du nom de l'expéditeur pour chaque message.
- Diffusion des messages à tous les clients.
- Historique des messages conservé pour les nouveaux clients.

## Exigences

- Go doit être installé sur votre système.

## Utilisationhttps://learn.zone01dakar.sn/git/maolo/atm-management-system.git

1. **Démarrage du serveur :**

   ```bash
   go run .
Le serveur écoutera par défaut sur le port 8989. Vous pouvez spécifier un port différent en utilisant : go run . "port"

## Connexion des clients :
Utilisez l'outil nc (NetCat) pour simuler les connexions clients. Exemple :
    nc localhost "port"