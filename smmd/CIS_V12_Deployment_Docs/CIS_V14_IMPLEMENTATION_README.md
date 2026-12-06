# CIS AWS Foundations Benchmark v1.4.0 Implementation

## Overview

This document describes the implementation of CIS AWS Foundations Benchmark v1.4.0 support in the Security Hub automation. The v1.4.0 pipeline runs in parallel with the existing v1.2.0 automation, using separate Lambda functions and state machine but sharing DynamoDB and other infrastructure.

## Architecture

### Shared Components
- **FindingsReceiver Lambda** - Enhanced with version detection, routes findings based on StandardsArn
- **DynamoDB Table** - Shared (StandardsControlArn includes version, so no collision)
- **SNS Topics** - Shared
- **Secrets Manager** - Shared (JIRA credentials)

### New v1.4.0-Specific Components
- **StateMachineV14** - State machine for v1.4.0 CIS controls
- **LogJiraTicketV14** - JIRA ticket creation (test config: CRWD project, azure-iom-alerts Slack)
- **UpdateFindingsV14** - Security Hub workflow status updates

## Implementation Details

### 1. Version Detection (FindingsReceiver)

**File**: `SecHubMNTVUSOrgFindingsReceiver/main.go`

**Changes**:
- Added `strings` and `os` imports
- Added environment variable `STATE_MACHINE_ARN_V14`
- Version detection logic:
  ```go
  if strings.Contains(f.ProductFields.StandardsArn, "/v/1.4.0") {
      // Route to v1.4.0 state machine
      statemachinearn = statemachinearnV14
  } else if strings.Contains(f.ProductFields.StandardsArn, "/v/1.2.0") {
      // Existing v1.2.0 logic (Legacy or Standard)
  }
  ```

### 2. State Machine V1.4 (StateMachineV14)

**Directory**: `SecHubMNTVUSOrgStateMachineV14/`

**Key Changes from v1.2.0**:
- Resource names: `SecurityHubFindingsManagerStateMachineV14Role`, `SecurityHubFindingsManagerStateMachineV14`
- CIS control field: `ProductFields.ControlId` (was `RuleId` in v1.2.0)
- Lambda ARNs: Points to `SecurityHubLogJiraTicketV14` and `SecurityHubUpdateFindingsV14`
- Control mapping: Direct duplication from v1.2.0 (same control numbers)

**CIS Controls Handled**:
- **SUPPRESS**: 1.14, 2.5, 2.7, 2.9, 4.3
- **CREATE JIRA**: 1.2, 1.4, 1.9, 1.10, 1.11, 1.16, 2.3, 4.2
- **IGNORE**: All other controls

### 3. LogJiraTicketV14

**Directory**: `SecHubMNTVUSOrgLogJiraTicketV14/`

**Configuration (TEST)**:
- JIRA Project: `CRWD` (changed from `SECHUB`)
- JIRA URL: https://surveymonkey.atlassian.net/browse/CRWD-xxx
- Slack Channel: `azure-iom-alerts`

**Changes from v1.2.0**:
- Header comment documenting v1.4.0 purpose
- JIRA project: `"SECHUB"` → `"CRWD"` (lines 248, 291)
- All other logic unchanged

### 4. UpdateFindingsV14

**Directory**: `SecHubMNTVUSOrgUpdateFindingsV14/`

**Changes from v1.2.0**:
- Header comment only
- No functional changes needed (works with v1.4.0 StandardsControlArn format)

## Control Mapping Strategy

### Phase 1: Direct Duplication (Current Implementation)

⚠️ **WARNING**: This is a bootstrap approach!

- v1.4.0 control numbers directly duplicated from v1.2.0
- Same number does NOT guarantee same meaning!
- Example: v1.4.0 control 1.5 = Root MFA, but v1.2.0 control 1.5 was something different

**Rationale**: Get v1.4.0 pipeline operational quickly for testing

### Phase 2: Semantic Refinement (Post-Deployment)

After initial deployment, refine control mapping:

1. **Query AWS Security Hub** for all active v1.4.0 findings
2. **Extract mapping**: `ControlId` → `SecurityControlId` (e.g., "1.5" → "IAM.9")
3. **Cross-reference** with v1.2.0 to identify:
   - Controls that changed meaning (same number, different check)
   - Controls removed in v1.4.0
   - New controls added in v1.4.0
4. **Update StateMachineV14** with correct control routing
5. **Adjust suppressions** based on actual security requirements

See `CIS_V12_TO_V14_CONTROL_MAPPING.md` for detailed mapping information.

## Test Configuration

### JIRA
- **Project**: `CRWD`
- **URL**: https://surveymonkey.atlassian.net/browse/CRWD-xxx
- **Purpose**: Validate v1.4.0 tickets before migrating to production

### Slack
- **Channel**: `azure-iom-alerts`
- **Purpose**: Monitor v1.4.0 notifications during validation

## Migration to Production

### Timeline
- **Week 1-2**: Test v1.4.0 pipeline with CRWD/azure-iom-alerts
- **Week 3**: Update to production JIRA/Slack if validation successful
- **Week 4-6**: Monitor production v1.4.0, keep v1.2.0 active
- **Week 7+**: Disable v1.2.0 in AWS Security Hub, archive v1.2.0 automation

### Migration Steps

#### Step 1: Validate v1.4.0 (Weeks 1-2)
1. Deploy all v1.4.0 components
2. Trigger test v1.4.0 findings
3. Verify JIRA tickets in CRWD project
4. Verify Slack notifications in azure-iom-alerts
5. Verify DynamoDB records (no collision with v1.2.0)
6. Verify Security Hub workflow status updates
7. Monitor for errors in CloudWatch logs

#### Step 2: Update to Production Config (Week 3)
1. **LogJiraTicketV14**:
   - Change JIRA project: `"CRWD"` → `"SECHUB"` (or current production project)
   - Update Slack channel to production channel
   - Redeploy Lambda
2. **Monitor**: Watch for 1-2 weeks alongside v1.2.0

#### Step 3: Disable v1.2.0 (Week 5)
1. **AWS Security Hub Console**: Disable "CIS AWS Foundations Benchmark v1.2.0" standard
2. **Verify**: No new v1.2.0 findings generated
3. **Monitor**: Confirm all findings now v1.4.0

#### Step 4: Archive v1.2.0 (Week 7+)
1. Keep v1.2.0 Lambdas deployed but inactive
2. Update READMEs with deprecation notice
3. Document sunset date
4. Optional: Remove v1.2.0 components after 30+ days stable

## DynamoDB Sharing - Why It's Safe

**Question**: Can v1.2.0 and v1.4.0 share the same DynamoDB table?

**Answer**: ✅ YES - Completely safe!

**Primary Key Structure**:
- **PK**: `APP#SECHUBAUTO#ACC#{awsAccountNumber}`
- **SK**: `CONTROLARN#{StandardsControlArn}#RESOURCEID#{resourceId}`

**Example Keys**:
```
v1.2.0: SK = CONTROLARN#...v/1.2.0/1.5#RESOURCEID#arn:aws:iam::123:root
v1.4.0: SK = CONTROLARN#...v/1.4.0/1.5#RESOURCEID#arn:aws:iam::123:root
```

**Why No Collision**:
- StandardsControlArn includes `/v/1.2.0/` or `/v/1.4.0/`
- Different versions = different SK values
- Same control number, same resource, different versions → separate records

**Benefit**: Single table for both versions, easy to query/compare, no migration needed

## Deployment Checklist

### Prerequisites
- [ ] AWS Security Hub has v1.4.0 enabled
- [ ] CRWD JIRA project exists and accessible
- [ ] azure-iom-alerts Slack channel exists
- [ ] JIRA credentials in Secrets Manager

### FindingsReceiver
- [ ] Deploy modified FindingsReceiver with version detection
- [ ] Add environment variable `STATE_MACHINE_ARN_V14`
- [ ] Test with sample v1.2.0 finding (should route to existing state machine)
- [ ] Test with sample v1.4.0 finding (should route to V14 state machine)

### StateMachineV14
- [ ] Create IAM role `SecurityHubFindingsManagerStateMachineV14Role`
- [ ] Deploy state machine from `template.yml`
- [ ] Create CloudWatch log group
- [ ] Verify Step Functions console shows new state machine
- [ ] Note state machine ARN for FindingsReceiver config

### LogJiraTicketV14
- [ ] Deploy Lambda function
- [ ] Configure IAM role with DynamoDB, Secrets Manager, Security Hub permissions
- [ ] Set environment variables (if any)
- [ ] Verify JIRA project is `CRWD` in code
- [ ] Test with sample finding

### UpdateFindingsV14
- [ ] Deploy Lambda function
- [ ] Configure IAM role with Security Hub permissions
- [ ] Test suppression functionality

### Verification
- [ ] End-to-end test with real v1.4.0 finding
- [ ] Check CloudWatch logs for all components
- [ ] Verify JIRA ticket created in CRWD
- [ ] Verify Slack notification (if configured)
- [ ] Verify DynamoDB record
- [ ] Verify Security Hub workflow status

## Troubleshooting

### v1.4.0 Findings Not Creating Tickets

**Symptoms**: v1.4.0 findings are not generating JIRA tickets

**Possible Causes**:
1. **Version detection failing**:
   - Check CloudWatch logs for FindingsReceiver
   - Verify `StandardsArn` contains `/v/1.4.0/`
   - Verify `STATE_MACHINE_ARN_V14` environment variable set

2. **Control not mapped**:
   - Check StateMachineV14 execution in Step Functions console
   - Verify control number in `ProductFields.ControlId`
   - May be falling through to `Default: Ignore`

3. **Lambda ARN incorrect**:
   - Verify LogJiraTicketV14 Lambda ARN in state machine
   - Check Lambda exists and is deployed

### DynamoDB Collision

**Symptoms**: JIRA tickets being overwritten or duplicated

**Root Cause**: Should not happen! StandardsControlArn includes version

**Investigation**:
- Query DynamoDB for affected finding
- Check SK value - should include `/v/1.2.0/` or `/v/1.4.0/`
- If collision occurring, StandardsControlArn may be malformed

### Control Mapping Incorrect

**Symptoms**: Wrong type of findings being ticketed or suppressed

**Root Cause**: Direct number duplication (Phase 1 approach)

**Solution**: Proceed to Phase 2 semantic refinement:
1. Query all v1.4.0 findings
2. Build `ControlId` → `SecurityControlId` mapping
3. Update StateMachineV14 routing based on actual control meanings

## Files Changed/Created

### Modified Files
- `SecHubMNTVUSOrgFindingsReceiver/main.go` - Added version detection

### New Files
- `SecHubMNTVUSOrgStateMachineV14/template.yml` - v1.4.0 state machine
- `SecHubMNTVUSOrgLogJiraTicketV14/main.go` - v1.4.0 JIRA logger (test config)
- `SecHubMNTVUSOrgLogJiraTicketV14/README.md` - Documentation
- `SecHubMNTVUSOrgUpdateFindingsV14/main.go` - v1.4.0 workflow updater
- `CIS_V12_TO_V14_CONTROL_MAPPING.md` - Control mapping reference
- `CIS_V14_IMPLEMENTATION_README.md` - This file

## References

- Implementation Plan: `/home/xchen/.claude/plans/this-is-an-automation-fuzzy-seahorse.md`
- Control Mapping: `CIS_V12_TO_V14_CONTROL_MAPPING.md`
- AWS Security Hub Documentation: https://docs.aws.amazon.com/securityhub/
- CIS AWS Foundations Benchmark: https://www.cisecurity.org/benchmark/amazon_web_services

## Contact

For questions or issues:
1. Check CloudWatch logs first
2. Review this README and control mapping doc
3. Verify configuration matches test/production requirements
4. Check AWS Security Hub console for finding structure
