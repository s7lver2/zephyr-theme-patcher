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

# Paths and usefull variables
DOTLOCALDIR = /home/$(USER)/.local
DOTLOCALBINDIR = $(DOTLOCALBINDIR)/bin

DOTCONFIGDIR = /home/$(USER)/.config

# System variables (do not touch)
USER = default
YAYPARUURL = https://aur.archlinux.org/$(AURHELPER).git
TEMPDIR = /tmp
CWD = $(shell pwd)


#################################################
#               system functions                #
#################################################

.checksys:
	UNAME_S := $(shell uname -s 2>/dev/null || echo Unknown)
	ifneq ($(findstring linux,$(PLATFORM)),)
    	ifneq ($(findstring Linux,$(UNAME_S)),Linux)
        	$(error No se puede construir target linux en $(UNAME_S).\n       Prueba con: make PLATFORM=windows o ejecuta en Linux.)
    	endif
	endif

.setupaurhelper:
	@if [[ -x /usr/bin/$(AURHELPER) ]]; then \
		$(info === $(AURHELPER) already installed, skipping... ===)
	else \
		echo "Instalando $(AURHELPER)..."; \
		$(info === installing $(AURHELPER)... ===)
		git clone $(YAYPARUURL) $(TEMPDIR)/$(AURHELPER); \
		cd $(TEMPDIR)/$(AURHELPER) && makepkg -si --noconfirm; \
		rm -rf $(TEMPDIR)/$(AURHELPER); \
		$(info === $(AURHELPER) sucessfully installed ===) \
	fi

.installpackagedepences:
	@if [[ $(PACKAGEHELPER) == pacman ]]; then
		$(info === installing pacakges with $(PACKAGEHELPER)... ===)
		@sudo pacman -Syu --noconfirm $(PACKAGES)
	@if [[ $(PACKAGEHELPER) == apt ]]; then
		$(info === installing pacakges with $(PACKAGEHELPER)... ===)
		@sudo apt install --noconfirm $(PACKAGES)


.installaurpackagedependences:
	$(info === installing AUR pacakges with $(AURHELPER)... ===)
	@$(AURHELPER) -S --noconfirm $(AURPACKAGES)

.copydotlocalfolder:
	$(info === copying files to $(DOTLOCALDIR)... ===)
	@cp -r $(VIRTUALDOTLOCALDIR)/. $(DOTLOCALDIR)/

##############################################
#               user functions               #
##############################################

all: .checksys .setupaurhelper .installpackagedepences .installaurpackagedependences .copydotlocalfolder