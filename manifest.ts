const manifest = {
    name: 'Calc',
    slug: 'calc',
    version: '0.5.3',
    description: 'Collaborative spreadsheets for your server',
    routes: { directory: 'screens' },
    nav: {
        label: 'Calc',
        icon: 'table',
        order: 20,
        shortcut: 's',
    },
    provider: { component: 'provider' },
    help: { directory: 'help' },
    migrations: { directory: 'pb-migrations' },
    collections: { register: 'collections', types: 'types' },
    // Automation catalog: the comment-added trigger and the append-row
    // action. The Go side (server/automation.go) resolves owners through
    // the workbook's participants rather than the comment's author.
    automation: { definitions: 'automation' },
    seed: { script: 'seed' },
    server: { package: 'server', module: 'tinycld.org/packages/calc' },
    // Contributes the `tinycld calc` command group — comments only. The
    // documents themselves are drive_items, which `tinycld drive` already owns.
    cli: {
        package: 'cli',
        module: 'tinycld.org/packages/calc/cli',
    },
    repository: { url: 'https://github.com/tinycld/calc' },
    dependencies: ['drive'],
    peerVersions: { '@tinycld/core': '>=0.13.0 <0.14.0' },
}

export default manifest
