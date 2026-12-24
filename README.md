# Nai
*Nix Application Inserter*

I was tired of having to do so many keyboard movements to add an app on Nix OS:
```sh
sudo nvim /etc/nixos/configuration.nix
Scroll to line ~230
i
<app>
:wq
sudo nixos-rebuild switch
```
So I made it one line.

```sh
sudo nai <app> -s
```

## WARNING
**Please backup your configuration before using Nai.**

This CLI app was made with my personal preferences and is not very customizable.
It inserts the argument passed to it under the line that contains "environment.systemPackages = with pkgs; [".
So if you use users.users.alice.packages... or home manager, then this will not work for you.

I will also admit that it kind of violates the philosophy of being verbose with commands, especially commands that touch a directory owned by root and not user.

## Installation
### With Flake
Add in your inputs block of your flake:
```nix
nai.url = "github/bmisz/nai";
```
In your configuration.nix add in environment.systemPackages = with pkgs; [:
```nix
inputs.nai.packages.${pkgs.stdenv.hostPlatform.system}.default
```

## Usage
**Nai must be ran with sudo or sudo-like privileges, as it works in the nixos directory which is not owned by the user.**

```sh
sudo nai <app>
```
Including the -s flag will automatically run `nixos-rebuild switch`
```sh
sudo nai <app> -s
```
*Note: nai does not check if <app> actually exists in the [nix packages repository](https://search.nixos.org/packages), please verify that it does.*


