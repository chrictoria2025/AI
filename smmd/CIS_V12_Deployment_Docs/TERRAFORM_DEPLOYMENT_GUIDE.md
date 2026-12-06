# Terraform Cloud Deployment Guide - CIS v1.4.0

## Overview

This guide covers deploying the CIS AWS Foundations Benchmark v1.4.0 automation components using Terraform Cloud connected to GitHub repos.

## Architecture

### Workflow
```
GitHub Repos → Terraform Cloud Workspaces → AWS US Audit Account
```

### Components to Deploy

| Component | GitHub Repo | Terraform Cloud Workspace | Purpose |
|-----------|-------------|---------------------------|---------|
| **StateMachineV14** | `SecHubMNTVUSOrgStateMachineV14` | New | v1.4.0 Step Functions state machine |
| **LogJiraTicketV14** | `SecHubMNTVUSOrgLogJiraTicketV14` | New | JIRA ticket Lambda (test config) |
| **UpdateFindingsV14** | `SecHubMNTVUSOrgUpdateFindingsV14` | New | Workflow update Lambda |
| **FindingsReceiver** | `SecHubMNTVUSOrgFindingsReceiver` | Existing | Update with v1.4.0 routing |

## Pre-Deployment Checklist

### 1. GitHub Repositories

Create 3 new GitHub repositories under your organization:

- [ ] **SecHubMNTVUSOrgStateMachineV14**
  - Push contents from: `/SecHubMNTVUSOrgStateMachineV14/`
  - Include: `template.yml`, `/tf/` directory

- [ ] **SecHubMNTVUSOrgLogJiraTicketV14**
  - Push contents from: `/SecHubMNTVUSOrgLogJiraTicketV14/`
  - Include: `main.go`, `README.md`, `/tf/` directory

- [ ] **SecHubMNTVUSOrgUpdateFindingsV14**
  - Push contents from: `/SecHubMNTVUSOrgUpdateFindingsV14/`
  - Include: `main.go`, `/tf/` directory

### 2. Terraform Cloud Workspaces

Create 3 new workspaces in Terraform Cloud:

#### Workspace: `SecHubMNTVUSOrgStateMachineV14`

**Settings:**
- **Execution Mode**: Remote
- **VCS Connection**: GitHub
- **Repository**: `<your-org>/SecHubMNTVUSOrgStateMachineV14`
- **VCS Branch**: `main` (or your default branch)
- **Working Directory**: `/tf`
- **Auto-apply**: ❌ Recommended to disable for initial deployment

**Terraform Variables** (copy from existing StateMachine workspace):
```hcl
region = "us-west-2"
awsaccountnum = "597570362051"  # US Audit account
managedby = "Terraform Cloud"
vcs = "GitHub"
vcsrepourl = "https://github.com/<your-org>/SecHubMNTVUSOrgStateMachineV14"
tforg = "surveymonkey-global-it"  # Your TF org
tfworkspace = "SecHubMNTVUSOrgStateMachineV14"
manager = "<your-team-email>"
projectid = "SecHubStateMachineV14"  # Must match in template.yml
connectionarn = "<your-github-connection-arn>"
providertype = "GitHub"
statemachinepipelinebucketname = "sechub-statemachine-v14-pipeline"  # New bucket name
statemachinepipelinereponame = "SecHubMNTVUSOrgStateMachineV14"
statemachinepipelinerepobranchtotrack = "main"
s3logbucketname = "<your-logging-bucket>"
s3logbucketprefix = "statemachinev14"
objownership = "BucketOwnerEnforced"
computetype = "BUILD_GENERAL1_SMALL"
codebuildimage = "aws/codebuild/amazonlinux2-x86_64-standard:5.0"
envtype = "LINUX_CONTAINER"
imagepullcreds = "CODEBUILD"
```

#### Workspace: `SecHubMNTVUSOrgLogJiraTicketV14`

**Settings:**
- **Execution Mode**: Remote
- **VCS Connection**: GitHub
- **Repository**: `<your-org>/SecHubMNTVUSOrgLogJiraTicketV14`
- **Working Directory**: `/tf`

**Terraform Variables** (copy from existing LogJiraTicket workspace):
```hcl
region = "us-west-2"
awsaccountnum = "597570362051"
managedby = "Terraform Cloud"
vcs = "GitHub"
vcsrepourl = "https://github.com/<your-org>/SecHubMNTVUSOrgLogJiraTicketV14"
tforg = "surveymonkey-global-it"
tfworkspace = "SecHubMNTVUSOrgLogJiraTicketV14"
manager = "<your-team-email>"
projectid = "SecHubLogJiraTicketV14"
connectionarn = "<your-github-connection-arn>"
providertype = "GitHub"
lambdapipelinebucketname = "sechub-logjiraticket-v14-pipeline"
lambdareponame = "SecHubMNTVUSOrgLogJiraTicketV14"
lambdarepobranchtotrack = "main"
s3logbucketname = "<your-logging-bucket>"
s3logbucketprefix = "logjiraticketv14"
computetype = "BUILD_GENERAL1_SMALL"
codebuildimage = "aws/codebuild/amazonlinux2-x86_64-standard:5.0"
envtype = "LINUX_CONTAINER"
imagepullcreds = "CODEBUILD"
```

#### Workspace: `SecHubMNTVUSOrgUpdateFindingsV14`

**Settings:**
- **Execution Mode**: Remote
- **VCS Connection**: GitHub
- **Repository**: `<your-org>/SecHubMNTVUSOrgUpdateFindingsV14`
- **Working Directory**: `/tf`

**Terraform Variables** (copy from existing UpdateFindings workspace):
```hcl
region = "us-west-2"
awsaccountnum = "597570362051"
managedby = "Terraform Cloud"
vcs = "GitHub"
vcsrepourl = "https://github.com/<your-org>/SecHubMNTVUSOrgUpdateFindingsV14"
tforg = "surveymonkey-global-it"
tfworkspace = "SecHubMNTVUSOrgUpdateFindingsV14"
manager = "<your-team-email>"
projectid = "SecHubUpdateFindingsV14"
connectionarn = "<your-github-connection-arn>"
providertype = "GitHub"
lambdapipelinebucketname = "sechub-updatefindings-v14-pipeline"
lambdareponame = "SecHubMNTVUSOrgUpdateFindingsV14"
lambdarepobranchtotrack = "main"
s3logbucketname = "<your-logging-bucket>"
s3logbucketprefix = "updatefindingsv14"
computetype = "BUILD_GENERAL1_SMALL"
codebuildimage = "aws/codebuild/amazonlinux2-x86_64-standard:5.0"
envtype = "LINUX_CONTAINER"
imagepullcreds = "CODEBUILD"
```

### 3. AWS Permissions

Ensure Terraform Cloud has permissions in AWS US Audit account:
- [ ] IAM role: `maps-SecOpsTerraformCloudAssumeRole`
- [ ] Permissions: Lambda, Step Functions, IAM, CloudWatch Logs, S3, CodePipeline, CodeBuild, CodeDeploy

## Deployment Order

**⚠️ IMPORTANT**: Deploy in this order to satisfy dependencies!

### Phase 1: Deploy V1.4.0 Lambda Functions

1. **UpdateFindingsV14** (no dependencies)
   - Navigate to Terraform Cloud workspace
   - Queue plan
   - Review plan output
   - Apply if no errors
   - **Note the Lambda ARN** from outputs

2. **LogJiraTicketV14** (no dependencies)
   - Queue plan
   - Review plan output
   - Apply
   - **Note the Lambda ARN** from outputs

### Phase 2: Deploy StateMachineV14

3. **StateMachineV14** (depends on V14 Lambdas)
   - ⚠️ **BEFORE deploying**: Verify `template.yml` has correct Lambda ARNs:
     ```yaml
     LogJiraTicket:
       Type: Task
       Resource: arn:aws:lambda:us-west-2:597570362051:function:SecurityHubLogJiraTicketV14:live
     
     SuppressFindingInSecHub:
       Type: Task
       Resource: arn:aws:lambda:us-west-2:597570362051:function:SecurityHubUpdateFindingsV14:live
     ```
   - Queue plan
   - Review plan output
   - Apply
   - **Note the State Machine ARN** from AWS Console

### Phase 3: Update FindingsReceiver

4. **FindingsReceiver** (depends on StateMachineV14 ARN)
   - Update workspace with new environment variable:
     ```hcl
     STATE_MACHINE_ARN_V14 = "arn:aws:states:us-west-2:597570362051:stateMachine:SecurityHubFindingsManagerStateMachineV14-<id>"
     ```
   - Push updated `main.go` to GitHub (already modified with version detection)
   - Queue plan in Terraform Cloud
   - Review plan - should show Lambda function update
   - Apply
   - Verify deployment successful

## Post-Deployment Verification

### 1. Verify Resources Created

Check AWS Console:

- [ ] **Step Functions**: `SecurityHubFindingsManagerStateMachineV14-<id>` exists
- [ ] **Lambda Functions**:
  - [ ] `SecurityHubLogJiraTicketV14`
  - [ ] `SecurityHubUpdateFindingsV14`
- [ ] **IAM Roles**:
  - [ ] `SecurityHubFindingsManagerStateMachineV14Role`
  - [ ] Lambda execution roles for both V14 functions
- [ ] **CloudWatch Log Groups**:
  - [ ] `/aws/lambda/SecurityHubLogJiraTicketV14`
  - [ ] `/aws/lambda/SecurityHubUpdateFindingsV14`
  - [ ] `SecurityHubFindingsManagerStateMachineV14LogGroup`

### 2. Test Version Detection

**Create test v1.2.0 finding:**
```bash
# Should route to existing state machine
# Check CloudWatch logs in FindingsReceiver for:
# "CIS v1.2.0 finding, routing to standard state machine"
```

**Create test v1.4.0 finding (or use existing):**
```bash
# Should route to V14 state machine
# Check CloudWatch logs in FindingsReceiver for:
# "CIS v1.4.0 finding detected, routing to v1.4.0 state machine"
```

### 3. End-to-End Test with v1.4.0 Finding

Use your example v1.4.0 finding (control 1.5 Root MFA):

1. **Trigger finding** (or wait for existing finding to update)

2. **Check FindingsReceiver logs**:
   ```
   CloudWatch → /aws/lambda/SecurityHubFindingsReceiver
   Look for: "CIS v1.4.0 finding detected"
   Verify: State machine ARN matches V14
   ```

3. **Check StateMachineV14 execution**:
   ```
   Step Functions Console → SecurityHubFindingsManagerStateMachineV14
   Verify: Execution shows control 1.5 routing
   Check: Should go to "Ignore" (1.5 not in duplicated control list)
   ```

4. **Expected behavior for control 1.5**:
   - ⚠️ Will go to `Default: Ignore` (not in current mapping)
   - This is expected! Control 1.5 needs to be added to state machine
   - See "Control Mapping Refinement" section below

5. **Test a mapped control**:
   - Trigger v1.4.0 finding for control 1.2, 1.4, 1.9, 1.10, 1.11, 1.16, 2.3, or 4.2
   - Should create JIRA ticket in **CRWD** project
   - Should send Slack notification to **azure-iom-alerts**
   - Check DynamoDB for record with v1.4.0 StandardsControlArn

## Control Mapping Refinement

After successful deployment, you'll likely need to refine the control mapping:

### Step 1: Audit Current v1.4.0 Findings

Query AWS Security Hub for all v1.4.0 findings:

```bash
aws securityhub get-findings \
  --filters '{"ProductFields": [{"Key": "StandardsArn", "Value": "arn:aws:securityhub:::standards/cis-aws-foundations-benchmark/v/1.4.0", "Comparison": "EQUALS"}], "ComplianceStatus": [{"Value": "FAILED", "Comparison": "EQUALS"}]}' \
  --region us-west-2 > v14-findings.json
```

### Step 2: Extract Control Mapping

Parse findings to build mapping:
```bash
# Extract ControlId → SecurityControlId mapping
jq '.Findings[] | {ControlId: .ProductFields.ControlId, SecurityControlId: .Compliance.SecurityControlId, Title: .Title}' v14-findings.json | sort -u
```

### Step 3: Compare with v1.2.0

Cross-reference v1.4.0 controls with v1.2.0 to identify:
- Controls with same number but different meaning
- New controls in v1.4.0
- Removed controls from v1.2.0

### Step 4: Update StateMachineV14

Edit `template.yml` in StateMachineV14 repo:
1. Add new controls that should create JIRA tickets
2. Add new controls that should be suppressed
3. Remove controls that don't exist in v1.4.0
4. Push to GitHub → Terraform Cloud will auto-apply (if enabled)

## Rollback Procedure

If issues arise:

### Rollback FindingsReceiver

1. **Revert version detection**:
   - Remove v1.4.0 routing logic from `main.go`
   - Push to GitHub
   - Terraform Cloud applies → Reverts to v1.2.0-only routing

2. **Findings behavior**:
   - v1.4.0 findings will be ignored (no route)
   - v1.2.0 findings continue working

### Destroy V1.4.0 Resources

Only if necessary (removes all v1.4.0 infrastructure):

1. Terraform Cloud → Workspace actions
2. Queue destroy plan for each workspace:
   - UpdateFindingsV14
   - LogJiraTicketV14
   - StateMachineV14

## Migration to Production

See `CIS_V14_IMPLEMENTATION_README.md` for complete migration guide.

**Quick summary**:
1. Validate v1.4.0 for 1-2 weeks with CRWD/azure-iom-alerts
2. Update LogJiraTicketV14:
   - Change JIRA project: `CRWD` → `SECHUB`
   - Update Slack channel to production
3. Disable v1.2.0 in Security Hub
4. Monitor for 1-2 weeks
5. Archive v1.2.0 automation

## Troubleshooting

### Terraform Plan Fails

**Error**: Resource already exists
- **Cause**: Resource name collision with v1.2.0
- **Fix**: Verify all resource names include `V14` suffix

**Error**: IAM permissions denied
- **Cause**: Terraform Cloud role missing permissions
- **Fix**: Check `maps-SecOpsTerraformCloudAssumeRole` has required policies

### Deployment Succeeds but Not Working

**Symptom**: v1.4.0 findings not processed

**Check**:
1. FindingsReceiver has `STATE_MACHINE_ARN_V14` environment variable
2. FindingsReceiver CloudWatch logs show version detection
3. StateMachineV14 ARN is correct
4. Lambda function ARNs in state machine are correct

**Symptom**: JIRA tickets not created

**Check**:
1. Control is in StateMachineV14 mapping (lines 98-137)
2. LogJiraTicketV14 Lambda has correct IAM permissions
3. JIRA credentials in Secrets Manager are accessible
4. CloudWatch logs for LogJiraTicketV14

## Files Reference

### Terraform Files Created

```
SecHubMNTVUSOrgStateMachineV14/tf/
├── main.tf          # Pipeline configuration
├── variables.tf     # Input variables
├── outputs.tf       # Output values
└── provider.tf      # AWS provider config

SecHubMNTVUSOrgLogJiraTicketV14/tf/
├── main.tf
├── variables.tf
├── outputs.tf
└── provider.tf

SecHubMNTVUSOrgUpdateFindingsV14/tf/
├── main.tf
├── variables.tf
├── outputs.tf
└── provider.tf
```

### Modified Files

```
SecHubMNTVUSOrgFindingsReceiver/
└── main.go          # Added version detection (lines 155, 179-208)
```

## Additional Resources

- **Implementation Guide**: `CIS_V14_IMPLEMENTATION_README.md`
- **Control Mapping**: `CIS_V12_TO_V14_CONTROL_MAPPING.md`
- **Terraform Cloud**: https://app.terraform.io/<your-org>
- **AWS Console**: https://us-west-2.console.aws.amazon.com/

## Support

For deployment issues:
1. Check CloudWatch logs
2. Review Terraform Cloud run logs
3. Verify AWS Console resources created
4. Check this guide's troubleshooting section
