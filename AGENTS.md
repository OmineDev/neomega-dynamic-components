# NeOmega Plugin Development

Implement the plugin requested by the user in this repository. Keep the change focused on the requested feature and use the SDK version already declared in `go.mod`.

## Learn the API

- Read `repeater/` for lifecycle, menus, player interaction and configuration. Read `command_reply/`, `packet_listener/` and `chunk_reader/` for focused examples of command results, packet listeners and chunk requests.
- Confirm exact types and method signatures from the SDK, using `go doc` or the SDK source resolved by `go list -f '{{.Dir}}' github.com/OmineDev/neomega-plugin-sdk/frame`.
- Use `frame` interfaces for host capabilities and the SDK's matching gophertunnel types for packets. Do not guess APIs; report a missing capability clearly.

## Implement a Component

- Put each plugin in its own ordinary Go package, for example `welcome/`.
- Embed `frame.BasicComponent` when useful. Register one factory in `init()` using `objectentry.Register`; the factory must return a new component instance for every configuration.
- Read component settings in `Init`, register menus and listeners in `Inject`, and call the embedded `BasicComponent` implementation when overriding either method.
- Use `frame.AsyncResult` for operations that complete asynchronously. Keep per-configuration state on the component instance.
- Copy the top-level fields from `repeater/repeater.json`. Set `名称` to the output archive filename, `来源` to `DynamicLoader`, and `是否禁用` to `false`. Put plugin-specific settings under `配置`; preserve existing user settings when updating a config.

## Build and Deliver

- Use the build script to select the Go version from the resolved SDK’s `.go-version`. Build for the platform where Omega Frame runs, which may differ from the development machine. For example: `./build.sh -package ./welcome linux`.
- The output defaults to `buildenv/<platform>/welcome.a`. Make the config `名称` match that filename.
- Tell the user to install the archive under `lang/DynamicLoader/` and its config under `config/`. After updating a plugin, run `reload` in Omega Frame. Include a concrete trigger and expected result for the requested feature.
- State exactly which builds and runtime checks were performed. Do not claim a plugin was loaded or tested in-game unless that was observed.
