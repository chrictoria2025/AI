# InspectorAdhocReporting
Report on CVEs that are released and received through various channels including Digital Shadows Threat Intel

Threat Intel > XSOAR > SNS Topic > InspectorAdhocReporting Lambda function

This function triggers the report generation for a CVE received through Inspector and CrowdStrike Spotlight.
The data for the vulnerabilities are created in CSV files and are put in different S3 bucket depending on the AWS Org and region.

The SNS message format that the lamda expects is below.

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
