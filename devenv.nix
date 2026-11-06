{ pkgs, ... }:
{
  packages = with pkgs; [
    git
    gh
    jq
    ripgrep
    sqlite
  ];
}
