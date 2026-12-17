# Discovery: Filter security rules catalog, artifacts, and scans for MODEL artifacts.
data "prisma-airs_supply_chain_security_rules" "all" {
  artifact_type = "MODEL"
}

data "prisma-airs_supply_chain_groups" "all" {
  depends_on = [prisma-airs_supply_chain_group.ml_models]
}

data "prisma-airs_supply_chain_artifacts" "models" {
  artifact_type = "MODEL"
}

data "prisma-airs_supply_chain_artifact_scans" "model_scans" {
  artifact_types = ["MODEL"]
}
