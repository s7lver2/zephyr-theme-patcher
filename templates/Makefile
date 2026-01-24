# Zephyr-theme-patcher generated file
# windows, linux
PLATFORM = linux

# yay, paru
AURHELPER = paru

# apt, pacman
PACKAGEHELPER = pacman

PACKAGES = git
AURPACKAGES = picom

VIRTUALFSPATH = $(CWD)/vfs
VIRTUALDOTLOCALDIR = $(VIRTUALFSPATH)/.local
VIRTUALDOTCONFIGDIR = $(VIRTUALFSPATH)/.config

# Paths and useful variables
CWD = $(shell pwd)

DOTLOCALDIR = /home/$(USER)/.local
DOTCONFIGDIR = /home/$(USER)/.config
DOTLOCALBINDIR = $(DOTLOCALDIR)/bin

# System variables (do not touch)
USER = $(shell whoami || echo Unknown)
YAYPARUURL = https://aur.archlinux.org/$(AURHELPER).git
TEMPDIR = /home/$(USER)/temp

#################################################
#               system functions                #
#################################################

UNAME_S := $(shell uname -s 2>/dev/null || echo Unknown)

# Protección: no permitir target linux si no estamos en Linux
ifneq ($(findstring linux,$(PLATFORM)),)
    ifneq ($(findstring Linux,$(UNAME_S)),Linux)
        $(error No se puede construir target linux en $(UNAME_S). Prueba con: make PLATFORM=windows o ejecuta en Linux.)
    endif
endif

.setupaurhelper:
	@if command -v $(AURHELPER) >/dev/null 2>&1; then \
		echo "=== $(AURHELPER) ya está instalado, saltando... ==="; \
	else \
		echo "=== Instalando $(AURHELPER) desde AUR... ==="; \
		git clone $(YAYPARUURL) $(TEMPDIR)/$(AURHELPER) || { echo "Error clonando repositorio"; exit 1; }; \
		(cd $(TEMPDIR)/$(AURHELPER) && makepkg -si --noconfirm) || { echo "Error compilando/instalando $(AURHELPER)"; exit 1; }; \
		rm -rf $(TEMPDIR)/$(AURHELPER); \
		echo "=== $(AURHELPER) instalado correctamente ==="; \
	fi

.installpackagedepences:
	@if [ "$(PACKAGEHELPER)" = "pacman" ]; then \
		echo "=== Instalando paquetes con $(PACKAGEHELPER)... ==="; \
		sudo pacman -Syu --noconfirm $(PACKAGES); \
	elif [ "$(PACKAGEHELPER)" = "apt" ]; then \
		echo "=== Instalando paquetes con $(PACKAGEHELPER)... ==="; \
		sudo apt update && sudo apt install -y $(PACKAGES); \
	else \
		echo "ERROR: PACKAGEHELPER '$(PACKAGEHELPER)' no soportado"; \
		exit 1; \
	fi

.installaurpackagedependences:
	@echo "=== Instalando paquetes AUR con $(AURHELPER)... ==="
	@$(AURHELPER) -S --noconfirm $(AURPACKAGES) || { echo "Error instalando paquetes AUR"; exit 1; }

.copydotlocalfolder:
	@echo "=== Copiando archivos a $(DOTLOCALDIR)... ==="
	@cp -r $(VIRTUALDOTLOCALDIR)/. $(DOTLOCALDIR)/ || { echo "Error copiando carpeta .local"; exit 1; }

.copydotconfigfolder:
	@echo "=== Copiando archivos a $(DOTCONFIGDIR)... ==="
	@cp -r $(VIRTUALDOTCONFIGDIR)/. $(DOTCONFIGDIR)/ || { echo "Error copiando carpeta .local"; exit 1; }

.clean:
	@echo "=== Cleaning temp files... ==="
	@rm -r $(TEMPDIR)

##############################################
#               user functions               #
##############################################

all: .setupaurhelper .installpackagedepences .installaurpackagedependences .copydotlocalfolder .copydotconfigfolder .clean
	@echo ""
	@echo "Instalación completada."