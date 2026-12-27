# Third-party dependency inventory

Exact installed direct dependencies at verification. Preserve original package/module LICENSE files when redistributing dependencies. Source package managers retain transitive licence files. No project-wide licence is invented by this inventory.

| Package | Version | Declared licence |
|---|---|---|
|next|16.5.3|MIT|
|react|19.3.1|MIT|
|react-dom|19.3.1|MIT|
|@tailwindcss/turbopack|4.3.3|MIT|
|@types/node|20.19.43|MIT|
|@types/react|19.3.0|MIT|
|@types/react-dom|19.3.0|MIT|
|eslint|9.39.5|MIT|
|eslint-config-next|16.5.3|MIT|
|tailwindcss|4.3.3|MIT|
|typescript|5.9.3|Apache-2.0|
|@electric-sql/pglite|0.6.4|Apache-2.0|
|@electric-sql/pglite-socket|0.3.5|Apache-2.0|

Go dependencies and exact versions: backend/go.mod and go.sum. golang.org/x/crypto and x/sys use BSD-3-Clause; pgx uses MIT; skip2/go-qrcode uses MIT. The original standalone pa2-poc/vendor tree retains its upstream notices. PGlite package manifests declare Apache-2.0; bundled PostgreSQL components retain their own upstream notices. The project documentation also describes Apache/PostgreSQL licensing; preserve component notices.
