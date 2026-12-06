# VulnReportRefresher
VulnReportRefresher Lambda function that gets notified of S3 object create events for vuln reports and refreshes Google Sheet

# DailyVulnReportRefresherStateMachine
![State Machine Design](https://github.com/mntv-secops/VulnReportRefresher/blob/main/images/DailyVulnReportRefresher09072024.png)

The state machine is triggered daily by an eventbridge rule. It uses the [GetOpenCVEList lambda function](https://github.com/mntv-secops/GetOpenCVEList) to scan the dynamodb for OPEN CVE IDs being tracked.
Thereafter the state machine loops through the CVE IDs and publishes a message to the SNS Topic in the format below.

```
{
    "CVEID":"CVE-2024-12345",
    "Sender":"xsoar"
}

or

{
    "CVEID":"CVE-2024-12345",
    "Sender":"vulnreportrefresher"
}
```

The sender value determines if processing or error receipt is sent back to SOC team email via an sns topic.

Currently the state machine has a wait state that waits 3 mins until the next CVE ID in the list is published as a message to the SNS because AWS Inspector currently only processes one report at a time per account and region.

Once the SNS message is published the same flow for Adhoc Vulnerability reporting takes into effect.

![Adhoc vulnerability reporting and management architecture](https://github.com/mntv-secops/VulnReportRefresher/blob/main/images/VulnAdhocReporting09072024.png)
- [Adhoc reporting lambda function and associated resources](https://github.com/mntv-secops/InspectorAdhocReporting)

