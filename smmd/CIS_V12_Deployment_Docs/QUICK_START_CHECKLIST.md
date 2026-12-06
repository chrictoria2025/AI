# CIS v1.4.0 Deployment - Quick Start Checklist

**Use this checklist to deploy CIS AWS Foundations Benchmark v1.4.0 support.**

---

## Phase 1: Create GitHub Repositories

- [ ] **Create 3 new GitHub repos** under your organization:

  **1. SecHubMNTVUSOrgStateMachineV14**
  ```bash
  # From local directory:
  cd SecHubMNTVUSOrgAutomation/SecHubMNTVUSOrgStateMachineV14
  git init
  git add template.yml tf/
  git commit -m "Initial commit - CIS v1.4.0 state machine"
  git remote add origin https://github.com/<your-org>/SecHubMNTVUSOrgStateMachineV14.git
  git push -u origin main
  ```

  **2. SecHubMNTVUSOrgLogJiraTicketV14**
  ```bash
  cd ../SecHubMNTVUSOrgLogJiraTicketV14
  git init
  git add main.go README.md tf/
  git commit -m "Initial commit - CIS v1.4.0 JIRA ticket Lambda"
  git remote add origin https://github.com/<your-org>/SecHubMNTVUSOrgLogJiraTicketV14.git
  git push -u origin main
  ```

  **3. SecHubMNTVUSOrgUpdateFindingsV14**
  ```bash
  cd ../SecHubMNTVUSOrgUpdateFindingsV14
  git init
  git add main.go tf/
  git commit -m "Initial commit - CIS v1.4.0 update findings Lambda"
  git remote add origin https://github.com/<your-org>/SecHubMNTVUSOrgUpdateFindingsV14.git
  git push -u origin main
  ```

---

## Phase 2: Create Terraform Cloud Workspaces

- [ ] **Workspace 1: SecHubMNTVUSOrgStateMachineV14**
  - Execution Mode: Remote
  - VCS: `<your-org>/SecHubMNTVUSOrgStateMachineV14`
  - Working Directory: `/tf`
  - Branch: `main`

- [ ] **Workspace 2: SecHubMNTVUSOrgLogJiraTicketV14**
  - Execution Mode: Remote
  - VCS: `<your-org>/SecHubMNTVUSOrgLogJiraTicketV14`
  - Working Directory: `/tf`
  - Branch: `main`

- [ ] **Workspace 3: SecHubMNTVUSOrgUpdateFindingsV14**
  - Execution Mode: Remote
  - VCS: `<your-org>/SecHubMNTVUSOrgUpdateFindingsV14`
  - Working Directory: `/tf`
  - Branch: `main`

---

## Phase 3: Configure Terraform Variables

Copy variables from corresponding v1.2.0 workspaces and update names:

- [ ] **StateMachineV14 variables**
  - `projectid` = "SecHubStateMachineV14"
  - `statemachinepipelinebucketname` = "sechub-statemachine-v14-pipeline"
  - `statemachinepipelinereponame` = "SecHubMNTVUSOrgStateMachineV14"
  - `tfworkspace` = "SecHubMNTVUSOrgStateMachineV14"
  - Copy all other variables from existing StateMachine workspace

- [ ] **LogJiraTicketV14 variables**
  - `projectid` = "SecHubLogJiraTicketV14"
  - `lambdapipelinebucketname` = "sechub-logjiraticket-v14-pipeline"
  - `lambdareponame` = "SecHubMNTVUSOrgLogJiraTicketV14"
  - `tfworkspace` = "SecHubMNTVUSOrgLogJiraTicketV14"
  - Copy all other variables from existing LogJiraTicket workspace

- [ ] **UpdateFindingsV14 variables**
  - `projectid` = "SecHubUpdateFindingsV14"
  - `lambdapipelinebucketname` = "sechub-updatefindings-v14-pipeline"
  - `lambdareponame` = "SecHubMNTVUSOrgUpdateFindingsV14"
  - `tfworkspace` = "SecHubMNTVUSOrgUpdateFindingsV14"
  - Copy all other variables from existing UpdateFindings workspace

---

## Phase 4: Deploy Infrastructure

**⚠️ Deploy in this order!**

- [ ] **1. Deploy UpdateFindingsV14**
  - Terraform Cloud → SecHubMNTVUSOrgUpdateFindingsV14 workspace
  - Queue Plan
  - Review output
  - Apply if no errors
  - **Copy Lambda ARN from outputs** (need for state machine)

- [ ] **2. Deploy LogJiraTicketV14**
  - Terraform Cloud → SecHubMNTVUSOrgLogJiraTicketV14 workspace
  - Queue Plan
  - Review output
  - Apply
  - **Copy Lambda ARN from outputs** (need for state machine)

- [ ] **3. Verify Lambda ARNs in StateMachineV14 template**
  - Edit `SecHubMNTVUSOrgStateMachineV14/template.yml`
  - Find lines 958 and 965
  - Verify ARNs match deployed Lambdas:
    ```yaml
    Resource: arn:aws:lambda:us-west-2:597570362051:function:SecurityHubLogJiraTicketV14:live
    Resource: arn:aws:lambda:us-west-2:597570362051:function:SecurityHubUpdateFindingsV14:live
    ```
  - Commit and push if changes needed

- [ ] **4. Deploy StateMachineV14**
  - Terraform Cloud → SecHubMNTVUSOrgStateMachineV14 workspace
  - Queue Plan
  - Review output
  - Apply
  - **Go to AWS Console → Step Functions**
  - **Copy State Machine ARN** (format: `arn:aws:states:us-west-2:597570362051:stateMachine:SecurityHubFindingsManagerStateMachineV14-<id>`)

- [ ] **5. Update FindingsReceiver**
  - Push modified `main.go` to existing FindingsReceiver GitHub repo
  - Terraform Cloud → SecHubMNTVUSOrgFindingsReceiver workspace
  - Add Terraform variable: `STATE_MACHINE_ARN_V14` = `<arn-from-step-4>`
  - Queue Plan
  - Review - should show Lambda update
  - Apply

---

## Phase 5: Verify Deployment

- [ ] **Check AWS Console resources created:**
  - Step Functions: `SecurityHubFindingsManagerStateMachineV14-<id>`
  - Lambda: `SecurityHubLogJiraTicketV14`
  - Lambda: `SecurityHubUpdateFindingsV14`
  - IAM Role: `SecurityHubFindingsManagerStateMachineV14Role`
  - CloudWatch Log Groups (3 new groups)

- [ ] **Check FindingsReceiver logs:**
  - CloudWatch → `/aws/lambda/SecurityHubFindingsReceiver`
  - Look for recent invocations
  - Verify no errors after redeployment

---

## Phase 6: Test v1.4.0 Pipeline

- [ ] **Test with v1.2.0 finding** (should route to existing):
  - Trigger v1.2.0 finding (or wait for existing)
  - Check FindingsReceiver logs for: `"CIS v1.2.0 finding, routing to standard state machine"`
  - Verify routes to existing state machine (not V14)

- [ ] **Test with v1.4.0 finding** (should route to V14):
  - Use your example (control 1.5) or trigger another v1.4.0 finding
  - Check FindingsReceiver logs for: `"CIS v1.4.0 finding detected, routing to v1.4.0 state machine"`
  - Check Step Functions console → StateMachineV14 → Should show new execution

- [ ] **Expected behavior for control 1.5** (Root MFA):
  - ⚠️ Will go to `Default: Ignore` (not in current mapping)
  - This is expected! Control needs to be added in Phase 7

- [ ] **Test with mapped control** (1.2, 1.4, 1.9, 1.10, 1.11, 1.16, 2.3, or 4.2):
  - Trigger v1.4.0 finding for one of these controls
  - Should create JIRA ticket in **CRWD** project
  - Check: https://surveymonkey.atlassian.net/browse/CRWD-xxx
  - Should send Slack notification to **azure-iom-alerts**
  - Check DynamoDB for record with v1.4.0 StandardsControlArn

---

## Phase 7: Refine Control Mapping

- [ ] **Query all v1.4.0 findings:**
  ```bash
  aws securityhub get-findings \
    --filters '{"ProductFields": [{"Key": "StandardsArn", "Value": "arn:aws:securityhub:::standards/cis-aws-foundations-benchmark/v/1.4.0", "Comparison": "EQUALS"}], "ComplianceStatus": [{"Value": "FAILED", "Comparison": "EQUALS"}]}' \
    --region us-west-2 > v14-findings.json
  ```

- [ ] **Extract control mappings:**
  ```bash
  jq '.Findings[] | {ControlId: .ProductFields.ControlId, SecurityControlId: .Compliance.SecurityControlId, Title: .Title}' v14-findings.json | sort -u
  ```

- [ ] **Update StateMachineV14 template:**
  - Add control 1.5 (Root MFA) and other v1.4.0 controls
  - Edit `template.yml` CISControls section (lines 95-137)
  - Push to GitHub → Terraform Cloud applies

- [ ] **Retest with control 1.5:**
  - Should now create JIRA ticket (if routed to LogJiraTicket)
  - Or suppress (if routed to SuppressFindingInSecHub)

---

## Phase 8: Monitor (1-2 Weeks)

- [ ] **Daily checks:**
  - CloudWatch logs for errors
  - CRWD JIRA project for new v1.4.0 tickets
  - azure-iom-alerts Slack channel for notifications
  - DynamoDB for v1.4.0 records
  - v1.2.0 still working (no regression)

- [ ] **Weekly review:**
  - Count v1.4.0 vs v1.2.0 findings
  - Verify control mapping accuracy
  - Adjust suppressions if needed

---

## Phase 9: Migrate to Production

*(After 1-2 weeks successful validation)*

- [ ] **Update LogJiraTicketV14 configuration:**
  - Edit `main.go` line 248 and 291: `"CRWD"` → `"SECHUB"` (or your production JIRA project)
  - Update Slack channel to production channel
  - Commit and push to GitHub
  - Terraform Cloud applies changes

- [ ] **Disable v1.2.0 in Security Hub:**
  - AWS Console → Security Hub → Standards
  - Find "CIS AWS Foundations Benchmark v1.2.0"
  - Disable standard
  - Confirm no new v1.2.0 findings generated

- [ ] **Monitor production for 1-2 weeks:**
  - All v1.4.0 findings routing correctly
  - JIRA tickets in production project
  - Slack notifications to production channel
  - No v1.2.0 findings generated

---

## Phase 10: Archive v1.2.0

*(After 30+ days stable)*

- [ ] **Mark v1.2.0 components as deprecated:**
  - Update READMEs
  - Document sunset date

- [ ] **Optional - Remove v1.2.0 infrastructure:**
  - Keep deployed for 30+ days
  - After validation period, destroy via Terraform Cloud if desired

---

## Troubleshooting Quick Reference

**Problem**: Terraform plan fails
- **Check**: Resource names include V14 suffix
- **Check**: IAM permissions for Terraform Cloud role

**Problem**: v1.4.0 findings not processed
- **Check**: FindingsReceiver has `STATE_MACHINE_ARN_V14` env var
- **Check**: FindingsReceiver CloudWatch logs show version detection
- **Check**: StateMachineV14 ARN is correct

**Problem**: JIRA tickets not created
- **Check**: Control is in StateMachineV14 mapping
- **Check**: LogJiraTicketV14 Lambda permissions
- **Check**: JIRA credentials in Secrets Manager

**Problem**: DynamoDB collision
- **Should not happen!** StandardsControlArn includes version
- **Investigate**: Check SK value includes `/v/1.4.0/`

---

## Success! ✅

When complete, you'll have:
- ✅ v1.2.0 and v1.4.0 running in parallel
- ✅ Automatic version detection and routing
- ✅ Shared DynamoDB (no collision)
- ✅ Test configuration validated
- ✅ Production-ready for migration

**Estimated Total Time**: 
- Phase 1-6 (Deployment): 2-4 hours
- Phase 7 (Mapping refinement): 2-4 hours
- Phase 8 (Monitoring): 1-2 weeks
- Phase 9-10 (Production migration): 1-2 weeks

**Total**: ~4-6 weeks from start to full production

---

## Next Steps After Completion

See detailed guides:
- **TERRAFORM_DEPLOYMENT_GUIDE.md** - Detailed Terraform instructions
- **CIS_V14_IMPLEMENTATION_README.md** - Complete implementation guide
- **CIS_V12_TO_V14_CONTROL_MAPPING.md** - Control mapping reference
- **CIS_V14_SUMMARY.md** - Project summary

Good luck! 🚀
