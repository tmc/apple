# Keep the provenance and rows consumed by the Swift coverage gate.
def declaration:
  {id, name, kind, verdict, public}
  + (if .introducedMacOS then {introducedMacOS} else {} end)
  + (if .reason then {reason} else {} end);

def census:
  {declarationIdentityVersion, module, target, macosFilter, interfaceSHA256,
   compiler, generatorRevision, generatorModified,
   declarations: [.declarations[] | select(.public) | declaration]};

def ledger:
  {declarationIdentityVersion, target, interfaces, counts, operationCounts,
   declarations: [.declarations[] | declaration + {module, generation}
     + (with_entries(select(.key as $key |
          ["goType", "metadataSymbol", "goMember", "operations", "skipReasons"] | index($key))))]};

if $kind == "census" then
  if type == "array" then map(census) else census end
elif $kind == "ledger" then
  ledger
else error("expected census or ledger receipt")
end
