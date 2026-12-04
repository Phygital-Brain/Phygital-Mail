// The app as `mygo build` packages it. The release workflow signs with the
// Developer ID it imports and notarizes (release.yml); elsewhere builds are
// signed ad hoc.
const env = process.env;
const provisioningProfile = env.MACOS_PROVISIONING_PROFILE;
const entitlements = env.MACOS_ENTITLEMENTS;
if (Boolean(provisioningProfile) !== Boolean(entitlements)) {
  throw new Error("Set both MACOS_PROVISIONING_PROFILE and MACOS_ENTITLEMENTS for communication notifications");
}

export default {
  name: "Phygital Mail",
  identifier: "io.phygital.mail",
  version: "0.1.0", // x-release-please-version
  copyright: "© 2026 Phygital Mail",
  icon: "assets/icon.png",
  main: "./cmd/phygital-mail",
  devUrl: "http://localhost:5173",
  devCommand: "cd web && bun run dev",
  buildCommand: "cd web && bun install --frozen-lockfile && bun run build",
  frontendDist: "web/dist",
  bindings: "web/src/mygo.ts",
  i18n: { dir: "internal/i18n", source: "en" },
  macos: {
    // Set both only for a signed build with an authorized profile (.github/actions/macos-sign/README.md).
    provisioningProfile,
    infoPlist: {
      NSUserActivityTypes: ["INSendMessageIntent"],
      NSSupportsAutomaticTermination: false,
    },
    signingIdentity: env.MACOS_SIGNING_IDENTITY || "-",
    // Native plugins are libraries other developers sign: the hardened runtime
    // loads them only with library validation off (docs/adr/0017-macos-library-validation.md).
    entitlements: entitlements || "assets/entitlements.plist",
    notarize: env.NOTARY_KEYCHAIN ? { keychainProfile: "notary", keychain: env.NOTARY_KEYCHAIN } : undefined,
  },
  windows: { signCommand: env.WINDOWS_SIGN_COMMAND },
  // Updates from GitHub Releases, signed with our own key (mygo keygen), not Apple.
  // The secret key stays out of the repo: MYGO_UPDATER_PRIVATE_KEY at build time (docs/updates.md).
  updates: {
    publicKey: "saDa1PkKoawOIO2m/SH4YcdLvAiDtTs29ivW51yLgPY=",
    github: "Phygital-Brain/Phygital-Mail",
  },
};
