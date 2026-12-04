{
  description = "pet - simple command-line snippet manager";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];

      forAllSystems =
        f:
        nixpkgs.lib.genAttrs systems (
          system:
          f {
            inherit system;
            pkgs = nixpkgs.legacyPackages.${system};
          }
        );

      # Everything the dev shell and the helper apps put on PATH.
      tools =
        pkgs: with pkgs; [
          go
          gopls
          gotools # goimports
          govulncheck
          golangci-lint
          gofumpt
          goreleaser
          gnumake
          git
          fzf
          shellcheck
          nixfmt
        ];

      version = "unstable-${self.shortRev or "dirty"}";

      mkPet =
        pkgs:
        pkgs.buildGoModule {
          pname = "pet";
          inherit version;
          src = self;
          vendorHash = "sha256-eZPEDJ6DpsyqiZtQU18XVPBF3D5c0gvN4jZ78RwMhos=";

          # Unit tests read HOME for the tilde expansion cases.
          preCheck = ''
            export HOME="$TMPDIR"
          '';
          ldflags = [
            "-s"
            "-w"
            "-X"
            "github.com/knqyf263/pet/cmd.version=${version}"
          ];

          # fzf is the default selector command.
          nativeBuildInputs = [ pkgs.makeWrapper ];
          postInstall = ''
            wrapProgram $out/bin/pet \
              --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.fzf ]}
          '';

          meta = {
            description = "Simple command-line snippet manager";
            homepage = "https://github.com/knqyf263/pet";
            license = pkgs.lib.licenses.mit;
            mainProgram = "pet";
            platforms = pkgs.lib.platforms.unix;
          };
        };

      # An app that runs a make target in the current directory with the
      # development tools available, so `nix run .#test` works without a
      # dev shell.
      mkMakeApp =
        pkgs: target:
        let
          runner = pkgs.writeShellApplication {
            name = "pet-${target}";
            runtimeInputs = tools pkgs;
            text = ''
              if [ ! -f Makefile ]; then
                echo "run this from the pet source tree" >&2
                exit 1
              fi
              exec make ${target} "$@"
            '';
          };
        in
        {
          type = "app";
          program = pkgs.lib.getExe runner;
        };

    in
    {
      packages = forAllSystems (
        { pkgs, ... }: {
          default = mkPet pkgs;
          pet = mkPet pkgs;
        }
      );

      devShells = forAllSystems (
        { system, pkgs }: {
          default = pkgs.mkShell {
            packages = tools pkgs ++ [ self.packages.${system}.default ];
            shellHook = ''
              echo "pet: make check (vet, lint, test) | make smoke | make build"
            '';
          };
        }
      );

      apps = forAllSystems (
        { system, pkgs }: {
          default = {
            type = "app";
            program = pkgs.lib.getExe self.packages.${system}.default;
          };
          test = mkMakeApp pkgs "test";
          check = mkMakeApp pkgs "check";
          lint = mkMakeApp pkgs "lint";
          fmt = mkMakeApp pkgs "fmt";
          build = mkMakeApp pkgs "build";
          smoke = mkMakeApp pkgs "smoke";
          vuln = mkMakeApp pkgs "vuln";
        }
      );

      # `nix fmt` passes no arguments, and nixfmt then waits on stdin, so
      # default to every .nix file in the tree.
      formatter = forAllSystems (
        { pkgs, ... }:
        pkgs.writeShellApplication {
          name = "nixfmt-tree";
          runtimeInputs = [ pkgs.nixfmt ];
          text = ''
            if [ "$#" -eq 0 ]; then
              mapfile -t files < <(find . -name '*.nix' \
                -not -path './.git/*' -not -path './.direnv/*' -not -path './result*')
              set -- "''${files[@]}"
            fi
            exec nixfmt "$@"
          '';
        }
      );

      checks = forAllSystems (
        { system, pkgs }: {
          # `nix build` runs the unit tests through buildGoModule.
          default = self.packages.${system}.default;

          format =
            pkgs.runCommandLocal "check-format"
              {
                nativeBuildInputs = [
                  pkgs.go
                  pkgs.gofumpt
                ];
              }
              ''
                cd ${self}
                unformatted="$(gofumpt -l .)"
                if [ -n "$unformatted" ]; then
                  echo "gofumpt would reformat:" >&2
                  echo "$unformatted" >&2
                  exit 1
                fi
                touch "$out"
              '';

          # The end to end script from the README, against the packaged binary.
          smoke =
            pkgs.runCommandLocal "check-smoke"
              {
                nativeBuildInputs = [
                  pkgs.bash
                  pkgs.coreutils
                  pkgs.gnused
                  pkgs.gnugrep
                ];
              }
              ''
                bash ${self}/scripts/smoke.sh ${self.packages.${system}.default}/bin/pet
                touch "$out"
              '';
        }
      );
    };
}
