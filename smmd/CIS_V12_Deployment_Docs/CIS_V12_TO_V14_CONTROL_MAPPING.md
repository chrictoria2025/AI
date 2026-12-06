# CIS AWS Foundations Benchmark v1.2.0 to v1.4.0 Control Mapping

## Purpose
This document maps the CIS v1.2.0 controls currently handled by the automation to v1.4.0 controls for initial implementation.

**⚠️ IMPORTANT:** This is a **direct number duplication** approach for bootstrapping the v1.4.0 pipeline. Control numbers may have different meanings between versions. This mapping should be refined based on `SecurityControlId` (e.g., IAM.9, CloudTrail.5) after initial deployment.

---

## Current v1.2.0 Standard State Machine Behavior

Source: `/home/xchen/mntvsecops/SecurityHubMNTVUSOrgAutomation/SecHubMNTVUSOrgStateMachine/template.yml` (lines 95-137)

### Controls that are SUPPRESSED (→ SuppressFindingInSecHub)

| v1.2.0 Control | Action | Notes |
|----------------|--------|-------|
| **1.14** | Suppress | |
| **2.5** | Suppress | |
| **2.7** | Suppress | |
| **2.9** | Suppress | |
| **4.3** | Suppress | |

### Controls that CREATE JIRA TICKETS

| v1.2.0 Control | Lambda Handler | Description Hint |
|----------------|----------------|------------------|
| **1.2** | IAMUsersNoMFAWithConsolePassword | IAM users with console access need MFA |
| **1.4** | AccessKey90DayRotationCheck | Access keys should be rotated every 90 days |
| **1.9** | IAMPasswordPolicy14OrGreater | Password policy minimum length 14+ chars |
| **1.10** | IAMPasswordPolicyPreventReuse | Password policy prevents reuse |
| **1.11** | IAMPasswordPolicyExpiryCheck | Password policy requires expiry |
| **1.16** | IAMPolicyAttachedToGroupsOrRoles | IAM policies should be attached to groups/roles, not users |
| **2.3** | CISLogArchiveCloudTrailBucketPublicCheck | CloudTrail log bucket should not be public |
| **4.2** | RDPPort3389OpenToQuad0Ingress | RDP port 3389 should not be open to 0.0.0.0/0 |

### Controls that are IGNORED (Default: Ignore)

All other CIS controls not listed above go to the state machine's `Default: Ignore` state and do not generate JIRA tickets or suppressions.

---

## v1.4.0 Initial Implementation Strategy

### Phase 1: Direct Duplication (Current)

For the initial v1.4.0 implementation, we will duplicate the same control numbers:

**StateMachineV14 will:**
1. Check `ProductFields.ControlId` (v1.4.0 uses `ControlId` instead of `RuleId`)
2. Apply the same suppression/ticketing logic for controls: 1.2, 1.4, 1.9, 1.10, 1.11, 1.14, 1.16, 2.3, 2.5, 2.7, 2.9, 4.2, 4.3
3. Route to the same Lambda handlers (v1.4.0 versions)

### Phase 2: Refinement (Post-Deployment)

After v1.4.0 pipeline is operational:

1. **Query all v1.4.0 findings** from AWS Security Hub
2. **Extract mapping:** `ControlId → SecurityControlId` (e.g., "1.5" → "IAM.9")
3. **Cross-reference with v1.2.0** to identify:
   - Controls that changed meaning (same number, different check)
   - Controls that were removed in v1.4.0
   - New controls added in v1.4.0
4. **Update StateMachineV14** with semantically correct control routing
5. **Adjust suppressions** based on actual security requirements

---

## Known Differences Between v1.2.0 and v1.4.0

From example v1.4.0 finding:
```json
{
  "ProductFields": {
    "ControlId": "1.5",  // v1.4.0 uses ControlId
    "StandardsArn": "arn:aws:securityhub:::standards/cis-aws-foundations-benchmark/v/1.4.0"
  },
  "Compliance": {
    "SecurityControlId": "IAM.9"  // Root MFA check
  }
}
```

**v1.4.0 control 1.5** = Root MFA (`IAM.9`)  
**v1.2.0 control 1.5** = Different check (need to verify from Legacy state machine)

This confirms controls were renumbered significantly!

---

## Field Name Changes

| v1.2.0 | v1.4.0 | Usage |
|--------|--------|-------|
| `ProductFields.RuleId` | `ProductFields.ControlId` | Control number for routing |
| Same | Same | `ProductFields.StandardsArn` (includes version) |
| Same | Same | `ProductFields.StandardsControlArn` (includes version) |
| N/A | Added | `Compliance.SecurityControlId` (underlying AWS control) |

---

## Deployment Notes

**Test Configuration:**
- JIRA Project: `CRWD` (https://surveymonkey.atlassian.net/browse/CRWD-xxx)
- Slack Channel: `azure-iom-alerts`

**Production Migration:**
- After 1-2 weeks validation, update to production JIRA/Slack
- Disable CIS v1.2.0 in AWS Security Hub
- Monitor for 1-2 weeks before archiving v1.2.0 automation

---

## References

- v1.2.0 Standard State Machine: `SecHubMNTVUSOrgAutomation/SecHubMNTVUSOrgStateMachine/template.yml`
- v1.2.0 Legacy State Machine: `SecHubMNTVUSOrgAutomation/SecHubMNTVUSOrgLegacyStateMachine/template.yml`
- Implementation Plan: `/home/xchen/.claude/plans/this-is-an-automation-fuzzy-seahorse.md`
