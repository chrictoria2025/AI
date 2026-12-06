# RUNBOOK: Deploy ChrisHostSecurityTest into a new AWS account

Audience: Claude Code, working in a checkout of the NEW repo after `scripts/export.sh` was run.
Rules: show `terraform plan` before every apply; never print secret values; stop and ask at every [ASK] step.

## 0. Inputs (collect first)
| Var | Meaning |
|---|---|
| NEW_ACCT | target AWS account ID |
| PROFILE | working AWS CLI profile for NEW_ACCT (`aws sso login --profile X`; user runs `! aws sso login ...`) |
| NEW_REPO | GitHub repo `mntv-secops/<name>`, branch `main` |
| TFC_ORG / TFC_WS | TFC org (must be `surveymonkey-global-it` to resolve the private module) and new workspace name |
| SHEET | same Google spreadsheet ID as source, or a new one (then edit `spreadsheetId` in main.go) |

Verify: `aws sts get-caller-identity --profile $PROFILE` returns NEW_ACCT. If not, STOP.

## 1. Copy code (from source repo)
`account-migration/scripts/export.sh <new-repo-checkout>` copies: main.go, go.mod, go.sum, buildspec.yml, .gitignore,
Dockerfile (public golang base, replaces the source-account ECR image), tf/*.tf (parameterized), tf/terraform.tfvars.example.
Never copy the `main` binary or `.claude/`. Commit and push to NEW_REPO `main`.

## 2. Network prerequisites (new account, us-west-2)
Need >=2 private subnets with NAT egress and one SG with egress 443. If none exist, create VPC + NAT (ask the user first).
Record subnet and SG IDs. The task has no public IP.

## 3. GitHub connection [ASK]
Create a CodeStar connection: `aws codestar-connections create-connection --provider-type GitHub --connection-name chrishostsecuritytest --profile $PROFILE`.
The user must open Console -> Developer Tools -> Connections and click "Update pending connection" to authorize. Record the ARN once status is AVAILABLE.

## 4. Terraform Cloud
1. `terraform login` (user runs it). Token must have access to org `surveymonkey-global-it`; the module
   `app.terraform.io/surveymonkey-global-it/ecsfargate-pipeline/aws` v0.3.9 is org-private. If 401/404 on init: request access, or use the fallback in section 9.
2. Create workspace TFC_WS (CLI-driven; no VCS needed): `terraform` cloud block in `tf/provider.tf` - set `workspaces.name = TFC_WS`.
3. Workspace authentication to AWS (pick one, ask the user):
   - Dynamic credentials (preferred): create IAM OIDC provider `app.terraform.io` (audience `aws.workload.identity`) and a role trusted for
     `organization:TFC_ORG:project:*:workspace:TFC_WS:run_phase:*`, then set workspace env vars `TFC_AWS_PROVIDER_AUTH=true`, `TFC_AWS_RUN_ROLE_ARN=<role>`.
   - Static: workspace env vars `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` (sensitive).
   The role needs admin-equivalent on ECR, S3, CodeBuild, CodePipeline, ECS, IAM, EventBridge, Logs.
4. Set variables (workspace Terraform vars, or `tf/terraform.tfvars` from the .example). All listed in `terraform.tfvars.example`.
   `google_credentials_secret_arn` needs step 5 done first (create the secret placeholder, then read its ARN).
   Keep `schedule_enabled=false` until cutover.

## 5. Secrets (us-west-2, NEW_ACCT) [ASK for values]
Create with these exact names (main.go reads them by name):
`OomnitzaApiToken`, `CrwdAutomationCredsMntvTenant`, `CrwdAutomationCredsMntvAiTenant`, `ZscalerAPIToken`, `CyberHavenApiKeyV2`, `google-credentials`.
`aws secretsmanager create-secret --name <n> --secret-string file://<f> --profile $PROFILE`.
Values come from the secret owners; copying from the source account (`--profile secops`) is allowed only with explicit user approval, piping value-to-value without echoing.
Then `aws secretsmanager describe-secret --secret-id google-credentials --query ARN` -> `google_credentials_secret_arn`.

## 6. Legacy Config aggregator [ASK - code decision]
main.go `getLegacyEC2DataFromConfigAgg` queries aggregator `smsecops-svmk-config-aggregator` with the task's OWN credentials.
That aggregator exists only in 226349544664, so in a new account SM Apply / Usabilla results will be empty/fail. Options:
 A (recommended): assume `arn:aws:iam::226349544664:role/g-secops-api` before that call (same pattern as `getOrgEC2DataFromConfigAgg`, which uses stscreds.NewAssumeRoleProvider).
   Terraform already grants this via `legacy_config_role_arn`. Requires owner of 226349544664 to trust the new task role (section 7).
 B: create an aggregator with the same name in NEW_ACCT (needs authorization from each source account) - heavy.
Implement A on a branch; show the diff to the user.

## 7. External trust changes (cannot be done by this session; give the user this text) 
After first `terraform apply`, get the task role ARN (`terraform output ecstaskrole`). Ask owners to add it to the trust policy
(`Principal.AWS`) of `g-secops-api` in accounts 226349544664, 597570362051 (US audit), 770287052800 (EU audit).
GCP project `awsorgaccountinfoupload`: add the new role/account to the Workload Identity Federation provider's allowed principals
and ensure it can edit spreadsheet SHEET.
Also check IP allowlists (Zscaler, Oomnitza, CyberHaven, Crowdstrike) for the new NAT EIP.

## 8. Apply and verify
1. `cd tf && terraform init && terraform plan -out plan.out` -> show summary -> [ASK] -> `terraform apply plan.out`.
2. Pipeline: `aws codepipeline get-pipeline-state --name <name> --profile $PROFILE` until Build succeeded. First run needs the GitHub connection AVAILABLE and the ECR repo to exist (module creates it).
3. Manual run once: `aws ecs run-task --cluster ECSPipelineTest-Cluster --task-definition chrishostsecuritytesttask --launch-type FARGATE --network-configuration "awsvpcConfiguration={subnets=[...],securityGroups=[...],assignPublicIp=DISABLED}" --profile $PROFILE`
4. `aws logs tail /ecs/chrishostsecuritytest --follow --profile $PROFILE`. Success = sheets `MMM-YYYY-CRWD/-ZS/-CH` written.
5. Troubleshoot: AccessDenied sts:AssumeRole -> section 7; Google 401/403 -> WIF; timeouts -> NAT/allowlist; image pull errors -> ECR repo/tag `latest` (pipeline tags `build-*`; see note below).
Note: the task definition references `:latest`, but buildspec pushes only `build-<id>` tags. Either add `docker tag ... :latest` + push in buildspec.yml
(recommended, 2 lines) or rely on the pipeline's ECS deploy action updating the image from imagedefinitions.json.

## 9. Fallback if the private TFC module is unavailable
Replace `module "ecspipeline"` with plain resources: aws_ecr_repository (+ lifecycle: keep 5 `build-` images), S3 pipeline bucket + log bucket,
CodeBuild (ARM_CONTAINER, `aws/codebuild/amazonlinux-aarch64-standard:3.0`, privileged, env AWS_ACCOUNT_ID/AWS_DEFAULT_REGION/IMAGE_REPO_NAME),
CodePipeline (Source: CodeStarSourceConnection; Build; Deploy: ECS with imagedefinitions.json), aws_ecs_cluster, task + exec roles
(policies in main.tf `ecstaskrolepolicy`/`ecstaskexecrolepolicy`), aws_ecs_task_definition (family chrishostsecuritytesttask, 1024 cpu / 4096 mem... module uses 2048/4096, ARM64).
Keep the CloudWatch log group, EventBridge rule/role/target resources already in main.tf (reference the new role ARNs directly).

## 10. Cutover
When verified: set `schedule_enabled=true`, apply. Disable the source-account rule `chrishostsecuritytestECSTaskTrigger` so only one writes the sheet.
