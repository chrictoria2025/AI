# GuardDutyMNTVUSOrgLambdaReceiver
GuardDuty MNTV US Org Lambda Receiver
This lambda function receives GuardDuty findings from SNS topics in 17 regions in the US Org and passes the findings to GuardDuty Findings Manager state machine.
The SNS topics arns are codified in the Events section of the template.yml file in this repo.

# Architecture Diagram
![alt text](https://github.com/mntv-secops/GuardDutyMNTVUSOrgLambdaReceiver/blob/main/GDArchitecture.png)

