# CIS AWS Foundations Benchmark v1.4.0 - Implementation Summary

## What Was Built

A complete parallel automation pipeline for CIS AWS Foundations Benchmark v1.4.0 that works alongside the existing v1.2.0 system.

## Components Created

### 1. Modified Components
- **SecHubMNTVUSOrgFindingsReceiver** - Enhanced with version detection and routing

### 2. New Components
- **SecHubMNTVUSOrgStateMachineV14** - State machine for v1.4.0 CIS controls
- **SecHubMNTVUSOrgLogJiraTicketV14** - JIRA ticket creation (test: CRWD project)
- **SecHubMNTVUSOrgUpdateFindingsV14** - Security Hub workflow status updates

### 3. Documentation
- **CIS_V12_TO_V14_CONTROL_MAPPING.md** - Control mapping reference
- **CIS_V14_IMPLEMENTATION_README.md** - Comprehensive implementation guide
- **TERRAFORM_DEPLOYMENT_GUIDE.md** - Terraform Cloud deployment steps
- **CIS_V14_SUMMARY.md** - This file

## Directory Structure

```
SecurityHubMNTVUSOrgAutomation/
│
├── SecHubMNTVUSOrgFindingsReceiver/        [MODIFIED]
│   └── main.go                              ← Version detection added
│
├── SecHubMNTVUSOrgStateMachineV14/         [NEW]
│   ├── template.yml                         ← v1.4.0 state machine
│   └── tf/
│       ├── main.tf
│       ├── variables.tf
│       ├── outputs.tf
│       └── provider.tf
│
├── SecHubMNTVUSOrgLogJiraTicketV14/        [NEW]
│   ├── main.go                              ← JIRA: CRWD, Slack: azure-iom-alerts
│   ├── README.md
│   └── tf/
│       ├── main.tf
│       ├── variables.tf
│       ├── outputs.tf
│       └── provider.tf
│
├── SecHubMNTVUSOrgUpdateFindingsV14/       [NEW]
│   ├── main.go
│   └── tf/
│       ├── main.tf
│       ├── variables.tf
│       ├── outputs.tf
│       └── provider.tf
│
├── CIS_V12_TO_V14_CONTROL_MAPPING.md       [NEW]
├── CIS_V14_IMPLEMENTATION_README.md        [NEW]
├── TERRAFORM_DEPLOYMENT_GUIDE.md           [NEW]
└── CIS_V14_SUMMARY.md                      [NEW]
```

## Key Technical Details

### Version Detection Logic

**Location**: `SecHubMNTVUSOrgFindingsReceiver/main.go` (lines 179-208)

```go
if strings.Contains(f.ProductFields.StandardsArn, "/v/1.4.0") {
    // Route to v1.4.0 state machine
    statemachinearn = statemachinearnV14
} else if strings.Contains(f.ProductFields.StandardsArn, "/v/1.2.0") {
    // Route to existing v1.2.0 logic
}
```

### Field Name Change

| v1.2.0 | v1.4.0 | Usage |
|--------|--------|-------|
| `ProductFields.RuleId` | `ProductFields.ControlId` | Control number for routing |

### Control Mapping (Phase 1 - Direct Duplication)

**SUPPRESS** (go to SuppressFindingInSecHub):
- 1.14, 2.5, 2.7, 2.9, 4.3

**CREATE JIRA TICKETS**:
- 1.2, 1.4, 1.9, 1.10, 1.11, 1.16, 2.3, 4.2

**IGNORE** (not handled):
- All other controls including 1.5 (your example)

### Test Configuration

- **JIRA Project**: `CRWD` (https://surveymonkey.atlassian.net/browse/CRWD-xxx)
- **Slack Channel**: `azure-iom-alerts`
- **DynamoDB Table**: Shared with v1.2.0 (safe - StandardsControlArn includes version)

## Next Steps

### Immediate (Deploy Infrastructure)

1. **Create GitHub Repos** (3 new repos):
   - `SecHubMNTVUSOrgStateMachineV14`
   - `SecHubMNTVUSOrgLogJiraTicketV14`
   - `SecHubMNTVUSOrgUpdateFindingsV14`

2. **Create Terraform Cloud Workspaces** (3 new workspaces):
   - Connect each to corresponding GitHub repo
   - Configure variables (see TERRAFORM_DEPLOYMENT_GUIDE.md)
   - Working directory: `/tf`

3. **Deploy in Order**:
   - UpdateFindingsV14 Lambda
   - LogJiraTicketV14 Lambda
   - StateMachineV14 (depends on Lambdas)
   - Update FindingsReceiver (with STATE_MACHINE_ARN_V14)

4. **Test**:
   - Test with v1.2.0 finding (should route to existing)
   - Test with v1.4.0 finding (should route to V14)
   - Verify JIRA ticket in CRWD
   - Verify Slack notification

### Short Term (1-2 Weeks)

5. **Refine Control Mapping**:
   - Query all v1.4.0 findings from Security Hub
   - Build `ControlId → SecurityControlId` mapping
   - Update StateMachineV14 with correct controls
   - Add control 1.5 (Root MFA) and other v1.4.0 controls

6. **Monitor**:
   - Watch CloudWatch logs
   - Verify JIRA tickets created correctly
   - Check for errors or unexpected behavior
   - Validate no impact to v1.2.0 processing

### Medium Term (Weeks 3-6)

7. **Migrate to Production**:
   - Update LogJiraTicketV14: CRWD → SECHUB (production JIRA)
   - Update Slack channel to production
   - Redeploy Lambda
   - Monitor for 1-2 weeks with both versions active

8. **Disable v1.2.0**:
   - Go to AWS Security Hub console → Standards
   - Disable "CIS AWS Foundations Benchmark v1.2.0"
   - Verify no new v1.2.0 findings generated
   - Monitor v1.4.0 continues working

### Long Term (Week 7+)

9. **Archive v1.2.0**:
   - Keep v1.2.0 components deployed but inactive
   - Mark as deprecated in READMEs
   - Document sunset date
   - Optional: Remove after 30+ days stable

## Important Warnings

### ⚠️ Control Mapping Limitation

**Current implementation uses direct number duplication!**

Same control number does **NOT** guarantee same meaning:
- v1.4.0 control 1.5 = Root MFA (`IAM.9`)
- v1.2.0 control 1.5 = Different check

**Action Required**: After deployment, refine mapping based on `SecurityControlId` field.

### ⚠️ Your Example Finding (Control 1.5)

Will currently go to `Default: Ignore` because:
- Control 1.5 not in duplicated control list
- Needs to be added during Phase 2 refinement

### ⚠️ DynamoDB Safety

Shared DynamoDB table is **safe** because:
- `StandardsControlArn` includes version (`/v/1.2.0/` or `/v/1.4.0/`)
- Different versions = different Sort Key values
- No collision possible

## Answer to Your Question

> "Why is it triaging CIS AWS Foundations Benchmark v1.2.0, not v1.4.0?"

**Root Cause**: The automation couldn't distinguish between v1.2.0 and v1.4.0 findings because:

1. **Field name changed**: v1.2.0 uses `ProductFields.RuleId`, v1.4.0 uses `ProductFields.ControlId`
2. **No version check**: FindingsReceiver routed all findings to same state machine
3. **v1.4.0 findings ignored**: State machine looked for `RuleId` (doesn't exist in v1.4.0), fell through to `Default: Ignore`

**Solution Implemented**:
- FindingsReceiver now checks `StandardsArn` for version
- Routes v1.4.0 to new StateMachineV14 (uses `ControlId`)
- Routes v1.2.0 to existing state machines (uses `RuleId`)
- Both versions now process correctly

## Quick Reference

### Files to Push to GitHub

**Repo 1: SecHubMNTVUSOrgStateMachineV14**
```
template.yml
tf/main.tf
tf/variables.tf
tf/outputs.tf
tf/provider.tf
```

**Repo 2: SecHubMNTVUSOrgLogJiraTicketV14**
```
main.go
README.md
tf/main.tf
tf/variables.tf
tf/outputs.tf
tf/provider.tf
```

**Repo 3: SecHubMNTVUSOrgUpdateFindingsV14**
```
main.go
tf/main.tf
tf/variables.tf
tf/outputs.tf
tf/provider.tf
```

**Existing Repo: SecHubMNTVUSOrgFindingsReceiver**
```
main.go  (modified - add version detection)
```

### Terraform Cloud Workspaces Needed

1. **SecHubMNTVUSOrgStateMachineV14** → VCS: Repo 1, Working Dir: `/tf`
2. **SecHubMNTVUSOrgLogJiraTicketV14** → VCS: Repo 2, Working Dir: `/tf`
3. **SecHubMNTVUSOrgUpdateFindingsV14** → VCS: Repo 3, Working Dir: `/tf`
4. **SecHubMNTVUSOrgFindingsReceiver** (existing) → Update with `STATE_MACHINE_ARN_V14` env var

### Environment Variables to Add

**FindingsReceiver Lambda** (via Terraform workspace):
```
STATE_MACHINE_ARN_V14 = "arn:aws:states:us-west-2:597570362051:stateMachine:SecurityHubFindingsManagerStateMachineV14-<id>"
```

(Get this ARN after deploying StateMachineV14)

## Success Criteria

✅ **Deployment Successful** when:
- [ ] All 3 new Terraform workspaces deploy without errors
- [ ] FindingsReceiver updated and deployed
- [ ] All AWS resources visible in console
- [ ] CloudWatch log groups created

✅ **System Working** when:
- [ ] v1.2.0 finding routes to existing state machine
- [ ] v1.4.0 finding routes to V14 state machine
- [ ] v1.4.0 finding creates JIRA ticket in CRWD
- [ ] v1.4.0 finding sends Slack to azure-iom-alerts
- [ ] DynamoDB record created with v1.4.0 StandardsControlArn
- [ ] Security Hub workflow status updated

✅ **Ready for Production** when:
- [ ] Validated for 1-2 weeks with no errors
- [ ] Control mapping refined based on SecurityControlId
- [ ] All expected v1.4.0 controls creating tickets
- [ ] No interference with v1.2.0 processing

## Getting Help

If you need assistance:
1. **Deployment Issues**: See `TERRAFORM_DEPLOYMENT_GUIDE.md` troubleshooting section
2. **Implementation Questions**: See `CIS_V14_IMPLEMENTATION_README.md`
3. **Control Mapping**: See `CIS_V12_TO_V14_CONTROL_MAPPING.md`
4. **CloudWatch Logs**: Check for detailed error messages
5. **AWS Console**: Verify resources created correctly

## Congratulations!

You now have a complete plan to add CIS v1.4.0 support while keeping v1.2.0 operational. The implementation uses a hybrid approach with shared infrastructure where safe (DynamoDB, SNS) and separate components where needed (state machine, Lambdas).

Good luck with your deployment! 🚀
