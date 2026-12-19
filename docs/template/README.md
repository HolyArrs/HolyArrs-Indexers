# The starter card and its rules

- [`card.json`](card.json) is the starter. Copy it to `indexers/<id>/card.json` and fill it in. Its values are examples.
- [`card.schema.json`](card.schema.json) holds the rules for a card.

Keep the `$schema` line at the top of your card. It points your editor at the rules, so VS Code and other editors that read JSON Schema suggest each key and mark wrong values as you type.

`cardcheck` tests a few more rules than a schema can say, such as the folder name matching `id`. What each field means is in [how indexers work](../how-indexers-work.md).
