self:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.services.shiraberu;
  inherit (lib) mkOption types;

  args =
    [ "-serve=${cfg.address}" ]
    ++ lib.concatMap (
      name:
      let
        list = cfg.providers.${name};
        flag = if name == "default" then "-p" else "-p-${name}";
      in
      lib.optional (list != null) "${flag}=${lib.concatStringsSep "," list}"
    ) (builtins.attrNames cfg.providers)
    ++ lib.optional (cfg.timeout != null) "-t=${cfg.timeout}"
    ++ lib.optional (cfg.rateLimit != null) "-r=${cfg.rateLimit}"
    ++ lib.optional (cfg.minResults != null) "-min=${toString cfg.minResults}"
    ++ lib.optional (cfg.maxResults != null) "-max=${toString cfg.maxResults}"
    ++ [ "-C=${lib.boolToString cfg.cache.enable}" ]
    ++ lib.optional (cfg.cache.directory != null) "-d=${cfg.cache.directory}"
    ++ lib.optional (cfg.cache.ttl != null) "-ttl=${cfg.cache.ttl}"
    ++ lib.optional (cfg.cache.maxEntries != null) "-max-cache=${toString cfg.cache.maxEntries}"
    ++ lib.optional (cfg.domains.block != [ ]) "-block=${lib.concatStringsSep "," cfg.domains.block}"
    ++ lib.optional (cfg.domains.boost != [ ]) "-boost=${lib.concatStringsSep "," cfg.domains.boost}"
    ++ lib.optional (cfg.safeSearch != null) "-safe=${cfg.safeSearch}"
    ++ lib.optional (cfg.region != null) "-region=${cfg.region}"
    ++ lib.optional (cfg.ui != null) "-ui=${cfg.ui}"
    ++ cfg.extraArgs;
in
{
  options.services.shiraberu = {
    enable = lib.mkEnableOption "shiraberu, a local multi-engine search web UI";

    package = mkOption {
      type = types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = lib.literalExpression "shiraberu.packages.\${system}.default";
      description = "The shiraberu package to use.";
    };

    address = mkOption {
      type = types.str;
      default = "127.0.0.1:7777";
      description = "Address the web UI and JSON API listen on.";
    };

    providers =
      let
        providerList =
          desc: example:
          mkOption {
            type = types.nullOr (types.listOf types.str);
            default = null;
            inherit example;
            description = desc;
          };
      in
      {
        default = providerList ''
          Providers for categories without their own list. Providers that
          don't support a category are skipped. `[ "all" ]` uses every provider
          of the category, `"-name"` excludes one, e.g. `[ "all" "-9gag" ]`. `null` uses shiraberu's default (`ddg`, or all
          providers of a category ddg doesn't support).
        '' [ "ddg" ];
        web = providerList "Providers for web search, overrides `default`." [
          "ddg"
          "brave"
          "yahoo"
        ];
        images = providerList "Providers for image search, overrides `default`." [
          "yandex"
          "commons"
          "openverse"
        ];
        videos = providerList "Providers for video search, overrides `default`." [
          "invidious"
          "sepiasearch"
          "odysee"
        ];
      };

    timeout = mkOption {
      type = types.nullOr types.str;
      default = null;
      example = "10s";
      description = "Search timeout per request. `null` uses shiraberu's default (15s).";
    };

    rateLimit = mkOption {
      type = types.nullOr types.str;
      default = null;
      example = "500ms";
      description = "Minimum delay between requests to the same provider.";
    };

    minResults = mkOption {
      type = types.nullOr types.ints.unsigned;
      default = null;
      description = "Keep requesting more pages until this many results are found.";
    };

    maxResults = mkOption {
      type = types.nullOr types.ints.unsigned;
      default = null;
      description = "Stop after this many results.";
    };

    cache = {
      enable = mkOption {
        type = types.bool;
        default = true;
        description = "Cache search results.";
      };
      directory = mkOption {
        type = types.nullOr types.str;
        default = null;
        example = "/tmp/shiraberu";
        description = "Cache directory. `null` uses `$XDG_CACHE_HOME/shiraberu`.";
      };
      ttl = mkOption {
        type = types.nullOr types.str;
        default = null;
        example = "1h";
        description = "How long cached results are kept.";
      };
      maxEntries = mkOption {
        type = types.nullOr types.ints.positive;
        default = null;
        description = "Maximum number of cached searches.";
      };
    };

    domains = {
      block = mkOption {
        type = types.listOf types.str;
        default = [ ];
        example = [
          "pinterest.*"
          "*.quora.com"
        ];
        description = ''
          Domain patterns to hide results from, added to those in
          `$XDG_CONFIG_HOME/shiraberu/block`. A pattern matches a host or any of
          its parent domains, `*` matches any characters.
        '';
      };
      boost = mkOption {
        type = types.listOf types.str;
        default = [ ];
        example = [
          "github.com"
          "wikipedia.org"
        ];
        description = ''
          Domain patterns to move to the top of results, added to those in
          `$XDG_CONFIG_HOME/shiraberu/boost`.
        '';
      };
    };

    safeSearch = mkOption {
      type = types.nullOr (
        types.enum [
          "off"
          "moderate"
          "strict"
        ]
      );
      default = null;
      description = "Default safe search level. `null` keeps each provider's own default.";
    };

    region = mkOption {
      type = types.nullOr types.str;
      default = null;
      example = "en-US";
      description = "Default region as language-COUNTRY, for providers that support it.";
    };

    ui = mkOption {
      type = types.nullOr types.path;
      default = null;
      description = ''
        Directory with a custom web UI: `search.html` and `read.html` replace
        the built-in pages, other files are served under `/ui/`.
      '';
    };

    extraArgs = mkOption {
      type = types.listOf types.str;
      default = [ ];
      example = [ "-v" ];
      description = "Extra command-line arguments.";
    };
  };

  config = lib.mkIf cfg.enable {
    home.packages = [ cfg.package ];

    systemd.user.services.shiraberu = {
      Unit.Description = "shiraberu search web UI";
      Service = {
        ExecStart = lib.escapeShellArgs ([ (lib.getExe cfg.package) ] ++ args);
        Restart = "on-failure";
      };
      Install.WantedBy = [ "default.target" ];
    };
  };
}
