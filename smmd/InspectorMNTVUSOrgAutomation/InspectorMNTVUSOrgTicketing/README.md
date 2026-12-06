# InspectorMNTVUSOrgTicketing
Create Jira Tickets for Inspector Findings



EventBridge → State Machine → InspectorMNTVUSOrgTicketing Lambda
    ↓
Parse Inspector Finding
    ↓
Extract Metadata
├─ Finding ID
├─ Account ID (226349544664)
├─ Region (us-west-2)
├─ Title (CWE-798: Use of Hard-coded Credentials)
├─ Description (vulnerability details)
├─ Severity (CRITICAL/HIGH)
└─ Code Location (file, line numbers)
    ↓
Map Severity → JIRA Priority
├─ CRITICAL → 1-Critical
└─ HIGH → 2-Major
    ↓
Create JIRA Ticket
├─ Project: SECHUB
├─ Summary: [MNTV US Org Inspector] {account} {region} {title}
├─ Description: Finding ID + full JSON
├─ Priority: 1-Critical or 2-Major
└─ Type: Task
    ↓
Get JIRA Credentials (Secrets Manager)
    ↓
POST to JIRA API
    ↓
Get JIRA Key (SECHUB-1234)
    ↓
Update Security Hub Finding
└─ Workflow Status: NEW → NOTIFIED
    ↓
Return JIRA URL
