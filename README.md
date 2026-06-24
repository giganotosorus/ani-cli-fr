# ani-cli-fr

⚠️ **En développement** - Ce projet est toujours en phase de développement. Toutes les fonctionnalités ne sont pas complètes et le code est loin d'être dans sa version finale. Des changements majeurs et des bugs peuvent être rencontrés lors de l'utilisation.

Un outil en ligne de commande pour regarder et télécharger des animés depuis le terminal, avec interface interactive.

## Principe

**ani-cli-fr** est une application CLI (Command Line Interface) qui vous permet de :

- **Rechercher** des animés par titre
- **Parcourir** les saisons et épisodes disponibles
- **Regarder** les épisodes directement dans le lecteur mpv
- **Télécharger** les épisodes pour une lecture hors ligne
- **Naviguer** facilement via une interface interactive dans le terminal

L'application récupère les animés depuis la source **animesama** et offre une interface utilisateur élégante basée sur Bubble Tea.

### Fonctionnalités principales

- Interface TUI (Text User Interface) interactive et responsive
- Recherche rapide d'animés
- Lecture directe avec mpv
- Téléchargement d'épisodes (via yt-dlp, ffmpeg ou aria2c)
- Support des arguments CLI pour les recherches rapides et téléchargements

## Installation

### Prérequis

Avant de compiler le projet, assurez-vous d'avoir installé :

#### Go
```bash
# Installez Go 1.18 ou plus récent
# Sur Ubuntu/Debian :
sudo apt-get install golang-go

# Sur Arch/Manjaro :
sudo pacman -S go

# Sur macOS avec Homebrew :
brew install go

# Vérifiez l'installation :
go version
```

#### Lecteur vidéo (mpv)
```bash
# Sur Ubuntu/Debian :
sudo apt-get install mpv

# Sur Arch/Manjaro :
sudo pacman -S mpv

# Sur macOS avec Homebrew :
brew install mpv

# Sur Fedora/RHEL :
sudo dnf install mpv
```

#### Outils de téléchargement (optionnel, mais recommandé)
```bash
# Pour yt-dlp (recommandé pour les flux m3u8) :
# Ubuntu/Debian :
sudo apt-get install yt-dlp
# Arch/Manjaro :
sudo pacman -S yt-dlp
# macOS :
brew install yt-dlp

# Pour ffmpeg (alternative pour les flux m3u8) :
# Ubuntu/Debian :
sudo apt-get install ffmpeg
# Arch/Manjaro :
sudo pacman -S ffmpeg
# macOS :
brew install ffmpeg

# Pour aria2c (pour les fichiers directs) :
# Ubuntu/Debian :
sudo apt-get install aria2
# Arch/Manjaro :
sudo pacman -S aria2
# macOS :
brew install aria2
```

### Installation des dépendances Go

```bash
# Naviguez dans le répertoire du projet
cd ani-cli-fr

# Installez les dépendances Go
go mod download
```

Les dépendances principales sont :
- `github.com/charmbracelet/bubbletea` - Framework TUI
- `github.com/charmbracelet/bubbles` - Composants TUI (liste, spinner, input)
- `github.com/charmbracelet/lipgloss` - Stylisation du texte terminal

## Compilation

### Compiler le projet

```bash
# Pour créer l'exécutable
go build -o ani-cli-fr

# L'exécutable sera créé dans le répertoire courant
./ani-cli-fr
```

### Compiler et installer globalement

```bash
# Pour installer l'exécutable dans $GOPATH/bin
go install

# Ensuite, vous pouvez utiliser la commande directement
ani-cli-fr
```

## Utilisation

### Mode interactif (par défaut)

```bash
# Lancer l'application
./ani-cli-fr

# L'application vous demande de rechercher un animé
# Utilisez les flèches pour naviguer et Entrée pour sélectionner
```

### Recherche rapide

```bash
# Rechercher un animé directement
./ani-cli-fr "Nom de l'anime"

# Exemple :
./ani-cli-fr "Attack on Titan"
```

### Télécharger au lieu de regarder

```bash
# Télécharger un épisode au lieu de le lire
./ani-cli-fr --download "Nom de l'anime"
```

### Raccourcis clavier

- **Flèches haut/bas** : Naviguer dans les listes
- **Entrée** : Sélectionner un élément
- **Ctrl+C / Échap** : Quitter l'application

Dans le menu de lecture :
- **Next** : Épisode suivant
- **Replay** : Relancer l'épisode actuel
- **Previous** : Épisode précédent
- **Select** : Retourner à la sélection d'épisode

## Structure du projet

```
ani-cli-fr/
├── main.go          # Point d'entrée et gestion des arguments CLI
├── model.go         # Modèle Bubble Tea et logique UI
├── menu.go          # Composants de menu et delegate
├── go.mod           # Dépendances Go
└── README.md        # Ce fichier
```

## Dépannage

### L'application ne trouve pas mpv
```bash
# Vérifiez que mpv est installé et dans PATH
which mpv

# Si absent, installez-le selon votre système d'exploitation
```

### Erreurs lors du téléchargement
- Assurez-vous qu'au moins un outil de téléchargement est installé (yt-dlp, ffmpeg ou aria2)
- Vérifiez votre connexion Internet
- Vérifiez que le répertoire de destination est accessible

### L'interface s'affiche mal
- Assurez-vous que votre terminal supporte les couleurs ANSI
- Agrandissez votre fenêtre de terminal
