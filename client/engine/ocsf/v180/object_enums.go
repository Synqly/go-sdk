package v180

// AccessGrantConsentTypeId Values
// Consent Type ID. The normalized identifier of how the grant was consented to.

// Unknown. The consent type is unknown.
const AccessGrant_ConsentType_Unknown AccessGrantConsentTypeId = 0
// Admin. An administrator consented on behalf of the organization or tenant.
const AccessGrant_ConsentType_Admin AccessGrantConsentTypeId = 1
// User. A user consented for themselves.
const AccessGrant_ConsentType_User AccessGrantConsentTypeId = 2
// System. The platform granted the access without an administrator or user consenting. For example, a pre-authorized application.
const AccessGrant_ConsentType_System AccessGrantConsentTypeId = 3
// Other. The consent type is not mapped. See the <code>consent_type</code> attribute, which contains a data source specific value.
const AccessGrant_ConsentType_Other AccessGrantConsentTypeId = 99

// AccessGrantStateId Values
// State ID. The normalized identifier of the grant state.

// Unknown. The grant state is unknown.
const AccessGrant_State_Unknown AccessGrantStateId = 0
// Active. The grant is in effect.
const AccessGrant_State_Active AccessGrantStateId = 1
// Inactive. The grant exists but is not in effect. For example, a suspended assignment.
const AccessGrant_State_Inactive AccessGrantStateId = 2
// Revoked. The grant was revoked.
const AccessGrant_State_Revoked AccessGrantStateId = 3
// Expired. The grant reached its expiration time.
const AccessGrant_State_Expired AccessGrantStateId = 4
// Other. The grant state is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const AccessGrant_State_Other AccessGrantStateId = 99

// AccessGrantTypeId Values
// Type ID. The normalized identifier of the grant type.

// Unknown. The grant type is unknown.
const AccessGrant_Type_Unknown AccessGrantTypeId = 0
// DelegatedPermission. Permissions or scopes granted to an application to act on behalf of a signed-in user. For example, an OAuth consent grant.
const AccessGrant_Type_DelegatedPermission AccessGrantTypeId = 1
// ApplicationPermission. Permissions granted to an application to act as itself, without a signed-in user. For example, an application role on an API granted to a service principal.
const AccessGrant_Type_ApplicationPermission AccessGrantTypeId = 2
// Assignment. A principal assigned to an application or resource, optionally with a role, giving it access to that application or resource.
const AccessGrant_Type_Assignment AccessGrantTypeId = 3
// Other. The grant type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const AccessGrant_Type_Other AccessGrantTypeId = 99

// AccountTypeId Values
// Type ID. The normalized account type identifier.

// Unknown. The account type is unknown.
const Account_Type_Unknown AccountTypeId = 0
// LDAPAccount
const Account_Type_LDAPAccount AccountTypeId = 1
// WindowsAccount
const Account_Type_WindowsAccount AccountTypeId = 2
// AWSIAMUser
const Account_Type_AWSIAMUser AccountTypeId = 3
// AWSIAMRole
const Account_Type_AWSIAMRole AccountTypeId = 4
// GCPAccount
const Account_Type_GCPAccount AccountTypeId = 5
// AzureADAccount. Note: The new product name for Azure AD is Microsoft Entra ID.
const Account_Type_AzureADAccount AccountTypeId = 6
// MacOSAccount
const Account_Type_MacOSAccount AccountTypeId = 7
// AppleAccount
const Account_Type_AppleAccount AccountTypeId = 8
// LinuxAccount
const Account_Type_LinuxAccount AccountTypeId = 9
// AWSAccount
const Account_Type_AWSAccount AccountTypeId = 10
// GCPProject
const Account_Type_GCPProject AccountTypeId = 11
// OCICompartment
const Account_Type_OCICompartment AccountTypeId = 12
// AzureSubscription
const Account_Type_AzureSubscription AccountTypeId = 13
// SalesforceAccount
const Account_Type_SalesforceAccount AccountTypeId = 14
// GoogleWorkspace
const Account_Type_GoogleWorkspace AccountTypeId = 15
// ServicenowInstance
const Account_Type_ServicenowInstance AccountTypeId = 16
// M365Tenant
const Account_Type_M365Tenant AccountTypeId = 17
// EmailAccount
const Account_Type_EmailAccount AccountTypeId = 18
// ActiveDirectoryAccount
const Account_Type_ActiveDirectoryAccount AccountTypeId = 19
// Other. The account type is not mapped.
const Account_Type_Other AccountTypeId = 99

// AdditionalRestrictionStatusId Values
// Status ID. The normalized status identifier indicating the applicability of this policy restriction.

// Unknown. The status is unknown.
const AdditionalRestriction_Status_Unknown AdditionalRestrictionStatusId = 0
// Applicable. This restriction is currently applicable and being enforced.
const AdditionalRestriction_Status_Applicable AdditionalRestrictionStatusId = 1
// Inapplicable. This restriction is not applicable.
const AdditionalRestriction_Status_Inapplicable AdditionalRestrictionStatusId = 2
// EvaluationError. This restriction could not be properly evaluated due to an error.
const AdditionalRestriction_Status_EvaluationError AdditionalRestrictionStatusId = 3
// Other. The status is not mapped. See the <code>status</code> attribute, which contains a data source specific value.
const AdditionalRestriction_Status_Other AdditionalRestrictionStatusId = 99

// AdvisoryInstallStateId Values
// Install State ID. The normalized install state ID of the Advisory.

// Unknown. The normalized install state is unknown.
const Advisory_InstallState_Unknown AdvisoryInstallStateId = 0
// Installed. The item is installed.
const Advisory_InstallState_Installed AdvisoryInstallStateId = 1
// NotInstalled. The item is not installed.
const Advisory_InstallState_NotInstalled AdvisoryInstallStateId = 2
// InstalledPendingReboot. The item is installed pending reboot operation.
const Advisory_InstallState_InstalledPendingReboot AdvisoryInstallStateId = 3
// Other. The install state is not mapped. See the <code>install_state</code> attribute, which contains a data source specific value.
const Advisory_InstallState_Other AdvisoryInstallStateId = 99

// AffectedPackageTypeId Values
// Type ID. The type of software package.

// Unknown. The type is unknown.
const AffectedPackage_Type_Unknown AffectedPackageTypeId = 0
// Application. An application software package.
const AffectedPackage_Type_Application AffectedPackageTypeId = 1
// OperatingSystem. An operating system software package.
const AffectedPackage_Type_OperatingSystem AffectedPackageTypeId = 2
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const AffectedPackage_Type_Other AffectedPackageTypeId = 99

// AgentTypeId Values
// Type ID. The normalized representation of an agent or sensor. E.g., EDR, vulnerability management, APM, backup & recovery, etc.

// Unknown. The type is unknown.
const Agent_Type_Unknown AgentTypeId = 0
// EndpointDetectionandResponse. Any EDR sensor or agent. Or any tool that provides similar threat detection, anti-malware, anti-ransomware, or similar capabilities. E.g., Crowdstrike Falcon, Microsoft Defender for Endpoint, Wazuh.
const Agent_Type_EndpointDetectionandResponse AgentTypeId = 1
// DataLossPrevention. Any DLP sensor or agent. Or any tool that provides similar data classification, data loss detection, and/or data loss prevention capabilities. E.g., Forcepoint DLP, Microsoft Purview, Symantec DLP.
const Agent_Type_DataLossPrevention AgentTypeId = 2
// Backup_Recovery. Any agent or sensor that provides backups, archival, or recovery capabilities. E.g., Azure Backup, AWS Backint Agent.
const Agent_Type_Backup_Recovery AgentTypeId = 3
// PerformanceMonitoring_Observability. Any agent or sensor that provides Application Performance Monitoring (APM), active tracing, profiling, or other observability use cases and optionally forwards the logs. E.g., New Relic Agent, Datadog Agent, Azure Monitor Agent.
const Agent_Type_PerformanceMonitoring_Observability AgentTypeId = 4
// VulnerabilityManagement. Any agent or sensor that provides vulnerability management or scanning capabilities. E.g., Qualys VMDR, Microsoft Defender for Endpoint, Crowdstrike Spotlight, Amazon Inspector Agent.
const Agent_Type_VulnerabilityManagement AgentTypeId = 5
// LogForwarding. Any agent or sensor that forwards logs to a 3rd party storage system such as a data lake or SIEM. E.g., Splunk Universal Forwarder, Tenzir, FluentBit, Amazon CloudWatch Agent, Amazon Kinesis Agent.
const Agent_Type_LogForwarding AgentTypeId = 6
// MobileDeviceManagement. Any agent or sensor responsible for providing Mobile Device Management (MDM) or Mobile Enterprise Management (MEM) capabilities. E.g., JumpCloud Agent, Esper Agent, Jamf Pro binary.
const Agent_Type_MobileDeviceManagement AgentTypeId = 7
// ConfigurationManagement. Any agent or sensor that provides configuration management of a device, such as scanning for software, license management, or applying configurations. E.g., AWS Systems Manager Agent, Flexera, ServiceNow MID Server.
const Agent_Type_ConfigurationManagement AgentTypeId = 8
// RemoteAccess. Any agent or sensor that provides remote access capabilities to a device. E.g., BeyondTrust, Amazon Systems Manager Agent, Verkada Agent.
const Agent_Type_RemoteAccess AgentTypeId = 9
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Agent_Type_Other AgentTypeId = 99

// AnalyticStateId Values
// State ID. The Analytic state identifier.

// Unknown. The state is unknown.
const Analytic_State_Unknown AnalyticStateId = 0
// Active. The Analytic is active.
const Analytic_State_Active AnalyticStateId = 1
// Suppressed. The Analytic is suppressed. For example, a user/customer has suppressed a particular detection signature in a security product.
const Analytic_State_Suppressed AnalyticStateId = 2
// Experimental. The Analytic is still under development and considered experimental.
const Analytic_State_Experimental AnalyticStateId = 3
// Other. The state is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const Analytic_State_Other AnalyticStateId = 99

// AnalyticTypeId Values
// Type ID. The analytic type ID.

// Unknown. The type is unknown.
const Analytic_Type_Unknown AnalyticTypeId = 0
// Rule. A Rule in security analytics refers to predefined criteria or conditions set to monitor, alert, or enforce policies, playing a crucial role in access control, threat detection, and regulatory compliance across security systems.
const Analytic_Type_Rule AnalyticTypeId = 1
// Behavioral. Behavioral analytics focus on monitoring and analyzing user or system actions to identify deviations from established patterns, aiding in the detection of insider threats, fraud, and advanced persistent threats (APTs).
const Analytic_Type_Behavioral AnalyticTypeId = 2
// Statistical. Statistical analytics pertains to analyzing data patterns and anomalies using statistical models to predict, detect, and respond to potential threats, enhancing overall security posture through informed decision-making.
const Analytic_Type_Statistical AnalyticTypeId = 3
// Learning_ML_DL_. Learning (ML/DL) encompasses techniques that can "learn" from known data to create analytics that generalize to new data. There may be a statistical component to these techniques, but it is not a requirement.
const Analytic_Type_Learning_ML_DL_ AnalyticTypeId = 4
// Fingerprinting. Fingerprinting is the technique of collecting detailed system data, including software versions and configurations, to enhance threat detection, data loss prevention (DLP), and endpoint detection and response (EDR) capabilities.
const Analytic_Type_Fingerprinting AnalyticTypeId = 5
// Tagging. Tagging refers to the practice of assigning labels or identifiers to data, users, assets, or activities to monitor, control access, and facilitate incident response across various security domains such as DLP and EDR.
const Analytic_Type_Tagging AnalyticTypeId = 6
// KeywordMatch. Keyword Match involves scanning content for specific terms to identify sensitive information, potential threats, or policy violations, aiding in DLP and compliance monitoring.
const Analytic_Type_KeywordMatch AnalyticTypeId = 7
// RegularExpressions. Regular Expressions are used to define complex search patterns for identifying, validating, and extracting specific data sets or threats within digital content, enhancing DLP, EDR, and threat detection mechanisms.
const Analytic_Type_RegularExpressions AnalyticTypeId = 8
// ExactDataMatch. Exact Data Match is a precise comparison technique used to detect the unauthorized use or exposure of specific, sensitive information, crucial for enforcing DLP policies and protecting against data breaches.
const Analytic_Type_ExactDataMatch AnalyticTypeId = 9
// PartialDataMatch. Partial Data Match involves identifying instances where segments of sensitive information or patterns match, facilitating nuanced DLP and threat detection without requiring complete data conformity.
const Analytic_Type_PartialDataMatch AnalyticTypeId = 10
// IndexedDataMatch. Indexed Data Match refers to comparing content against a pre-compiled index of sensitive information to efficiently detect and prevent unauthorized access or breaches, streamlining DLP and compliance efforts.
const Analytic_Type_IndexedDataMatch AnalyticTypeId = 11
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Analytic_Type_Other AnalyticTypeId = 99

// ApplicationPublisherTypeId Values
// Publisher Type ID. The normalized identifier of the application's publisher type, relative to the organization or tenant the application is registered in or connected to.

// Unknown. The publisher type is unknown.
const Application_PublisherType_Unknown ApplicationPublisherTypeId = 0
// PlatformVendor. Published by the vendor of the platform the entity is registered in or runs on.
const Application_PublisherType_PlatformVendor ApplicationPublisherTypeId = 1
// Internal. Published by the organization or tenant itself.
const Application_PublisherType_Internal ApplicationPublisherTypeId = 2
// ThirdParty. Published by another organization.
const Application_PublisherType_ThirdParty ApplicationPublisherTypeId = 3
// Other. The publisher type is not mapped. See the <code>publisher_type</code> attribute, which contains a data source specific value.
const Application_PublisherType_Other ApplicationPublisherTypeId = 99

// ApplicationRiskLevelId Values
// Risk Level ID. The normalized risk level id.

// Info
const Application_RiskLevel_Info ApplicationRiskLevelId = 0
// Low
const Application_RiskLevel_Low ApplicationRiskLevelId = 1
// Medium
const Application_RiskLevel_Medium ApplicationRiskLevelId = 2
// High
const Application_RiskLevel_High ApplicationRiskLevelId = 3
// Critical
const Application_RiskLevel_Critical ApplicationRiskLevelId = 4
// Other. The risk level is not mapped. See the <code>risk_level</code> attribute, which contains a data source specific value.
const Application_RiskLevel_Other ApplicationRiskLevelId = 99

// AuthFactorFactorTypeId Values
// Factor Type ID. The normalized identifier for the authentication factor.

// Unknown
const AuthFactor_FactorType_Unknown AuthFactorFactorTypeId = 0
// SMS. User receives and inputs a code sent to their mobile device via SMS text message.
const AuthFactor_FactorType_SMS AuthFactorFactorTypeId = 1
// SecurityQuestion. The user responds to a security question as part of a question-based authentication factor
const AuthFactor_FactorType_SecurityQuestion AuthFactorFactorTypeId = 2
// PhoneCall. System calls the user's registered phone number and requires the user to answer and provide a response.
const AuthFactor_FactorType_PhoneCall AuthFactorFactorTypeId = 3
// Biometric. Devices that verify identity-based on user's physical identifiers, such as fingerprint scanners or retina scanners.
const AuthFactor_FactorType_Biometric AuthFactorFactorTypeId = 4
// PushNotification. Push notification is sent to user's registered device and requires the user to acknowledge.
const AuthFactor_FactorType_PushNotification AuthFactorFactorTypeId = 5
// HardwareToken. Physical device that generates a code to be used for authentication.
const AuthFactor_FactorType_HardwareToken AuthFactorFactorTypeId = 6
// OTP. Application generates a one-time password (OTP) for use in authentication.
const AuthFactor_FactorType_OTP AuthFactorFactorTypeId = 7
// Email. A code or link is sent to a user's registered email address.
const AuthFactor_FactorType_Email AuthFactorFactorTypeId = 8
// U2F. Typically involves a hardware token, which the user physically interacts with to authenticate.
const AuthFactor_FactorType_U2F AuthFactorFactorTypeId = 9
// WebAuthn. Web-based API that enables users to register devices as authentication factors.
const AuthFactor_FactorType_WebAuthn AuthFactorFactorTypeId = 10
// Password. The user enters a password that they have previously established.
const AuthFactor_FactorType_Password AuthFactorFactorTypeId = 11
// Other
const AuthFactor_FactorType_Other AuthFactorFactorTypeId = 99

// AuthenticationTokenTypeId Values
// Type ID. The normalized authentication token type identifier. This attribute restricts the base <code>token.type_id</code> enum to only protocol-specific authentication token types (values 0, 1-5, 99). API tokens and client tokens (values 6-7) are not valid for <code>authentication_token</code> - use the base <code>token</code> object for those types.

// Unknown. The Authentication token type is unknown.
const AuthenticationToken_Type_Unknown AuthenticationTokenTypeId = 0
// TicketGrantingTicket. Ticket Granting Ticket (TGT) for Kerberos.
const AuthenticationToken_Type_TicketGrantingTicket AuthenticationTokenTypeId = 1
// ServiceTicket. Service Ticket (ST) for Kerberos.
const AuthenticationToken_Type_ServiceTicket AuthenticationTokenTypeId = 2
// IdentityToken. Identity (ID) Token for OIDC.
const AuthenticationToken_Type_IdentityToken AuthenticationTokenTypeId = 3
// RefreshToken. Refresh Token for OIDC.
const AuthenticationToken_Type_RefreshToken AuthenticationTokenTypeId = 4
// SAMLAssertion. Authentication Assertion for SAML.
const AuthenticationToken_Type_SAMLAssertion AuthenticationTokenTypeId = 5
// ClientToken. Client Token issued by an Identity Provider (IdP) for application authentication. Use this value for IdP-issued tokens used for service-to-service authentication. Examples: Microsoft Entra ID Application Registration client secrets, Okta API tokens, Auth0 Machine-to-Machine tokens. Key characteristic: These tokens are issued by Identity Providers, not by individual services.
const AuthenticationToken_Type_ClientToken AuthenticationTokenTypeId = 6
// APIToken. A generic API token or API key used for authenticating API requests. Use this value for service-specific API authentication tokens that are NOT issued by Identity Providers. Examples: REST API keys, GraphQL API keys, Stripe API keys, Twilio API keys, AWS API keys. Key characteristic: These tokens are issued by individual services/platforms, not by Identity Providers.
const AuthenticationToken_Type_APIToken AuthenticationTokenTypeId = 7
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const AuthenticationToken_Type_Other AuthenticationTokenTypeId = 99

// CheckSeverityId Values
// Severity ID. The normalized severity identifier that maps severity levels to standard severity levels. For example CIS Benchmark: <code>Level 2</code> maps to <code>4</code> (High), <code>Level 1</code> maps to <code>3</code> (Medium). For DISA STIG: <code>CAT I</code> maps to <code>5</code> (Critical), <code>CAT II</code> maps to <code>4</code> (High), and <code>CAT III</code> maps to <code>3</code> (Medium).

// Unknown. The severity is unknown.
const Check_Severity_Unknown CheckSeverityId = 0
// Informational. Informational message. No action required.
const Check_Severity_Informational CheckSeverityId = 1
// Low. The user decides if action is needed.
const Check_Severity_Low CheckSeverityId = 2
// Medium. Maps to CIS Benchmark <code>Level 1</code> - Essential security settings recommended for all systems, or DISA STIG <code>CAT III</code> - Action is required but the situation is not serious at this time.
const Check_Severity_Medium CheckSeverityId = 3
// High. Maps to CIS Benchmark <code>Level 2</code> - More restrictive and security-focused settings for sensitive environments, or DISA STIG <code>CAT II</code> - Action is required immediately.
const Check_Severity_High CheckSeverityId = 4
// Critical. Maps to DISA STIG <code>CAT I</code> - Action is required immediately and the scope is broad.
const Check_Severity_Critical CheckSeverityId = 5
// Fatal. An error occurred but it is too late to take remedial action.
const Check_Severity_Fatal CheckSeverityId = 6
// Other. The severity is not mapped. See the <code>severity</code> attribute, which contains a data source specific value.
const Check_Severity_Other CheckSeverityId = 99

// CheckStatusId Values
// Status ID. The normalized status identifier of the compliance check.

// Unknown. The status is unknown.
const Check_Status_Unknown CheckStatusId = 0
// Pass. The compliance check passed for all the evaluated resources.
const Check_Status_Pass CheckStatusId = 1
// Warning. The compliance check did not yield a result due to missing information.
const Check_Status_Warning CheckStatusId = 2
// Fail. The compliance check failed for at least one of the evaluated resources.
const Check_Status_Fail CheckStatusId = 3
// Other. The event status is not mapped. See the <code>status</code> attribute, which contains a data source specific value.
const Check_Status_Other CheckStatusId = 99

// ComplianceControlAssessmentStatusId Values
// Assessment Status ID. The normalized assessment result of the control.

// Unknown. The assessment result is unknown.
const ComplianceControl_AssessmentStatus_Unknown ComplianceControlAssessmentStatusId = 0
// Pass. The control or test passed.
const ComplianceControl_AssessmentStatus_Pass ComplianceControlAssessmentStatusId = 1
// Warning. The assessment did not yield a definitive result.
const ComplianceControl_AssessmentStatus_Warning ComplianceControlAssessmentStatusId = 2
// Fail. The control or test failed.
const ComplianceControl_AssessmentStatus_Fail ComplianceControlAssessmentStatusId = 3
// NotAssessed. The control or test has not been assessed.
const ComplianceControl_AssessmentStatus_NotAssessed ComplianceControlAssessmentStatusId = 4
// NotApplicable. The control or test is not applicable.
const ComplianceControl_AssessmentStatus_NotApplicable ComplianceControlAssessmentStatusId = 5
// Other. The assessment status is not mapped. See the <code>assessment_status</code> attribute, which contains a data source specific value.
const ComplianceControl_AssessmentStatus_Other ComplianceControlAssessmentStatusId = 99

// ComplianceControlImplementationStatusId Values
// Implementation Status ID. The normalized implementation state of the control.

// Unknown. The implementation state is unknown.
const ComplianceControl_ImplementationStatus_Unknown ComplianceControlImplementationStatusId = 0
// NotImplemented. The control is not implemented.
const ComplianceControl_ImplementationStatus_NotImplemented ComplianceControlImplementationStatusId = 1
// Partial. The control is partially implemented.
const ComplianceControl_ImplementationStatus_Partial ComplianceControlImplementationStatusId = 2
// Implemented. The control is fully implemented.
const ComplianceControl_ImplementationStatus_Implemented ComplianceControlImplementationStatusId = 3
// Other. The implementation status is not mapped. See the <code>implementation_status</code> attribute, which contains a data source specific value.
const ComplianceControl_ImplementationStatus_Other ComplianceControlImplementationStatusId = 99

// ComplianceEvidenceEvidenceTypeId Values
// Evidence Type ID. The normalized type of the evidence artifact.

// Unknown. The evidence type is unknown.
const ComplianceEvidence_EvidenceType_Unknown ComplianceEvidenceEvidenceTypeId = 0
// Document. A document or file.
const ComplianceEvidence_EvidenceType_Document ComplianceEvidenceEvidenceTypeId = 1
// Screenshot. A screenshot.
const ComplianceEvidence_EvidenceType_Screenshot ComplianceEvidenceEvidenceTypeId = 2
// Export. A data export.
const ComplianceEvidence_EvidenceType_Export ComplianceEvidenceEvidenceTypeId = 3
// Link. A link to an external artifact.
const ComplianceEvidence_EvidenceType_Link ComplianceEvidenceEvidenceTypeId = 4
// Attestation. A signed attestation.
const ComplianceEvidence_EvidenceType_Attestation ComplianceEvidenceEvidenceTypeId = 5
// Other. The evidence type is not mapped. See the <code>evidence_type</code> attribute, which contains a data source specific value.
const ComplianceEvidence_EvidenceType_Other ComplianceEvidenceEvidenceTypeId = 99

// ComplianceTestAssessmentStatusId Values
// Assessment Status ID. The normalized current result of the test.

// Unknown. The assessment result is unknown.
const ComplianceTest_AssessmentStatus_Unknown ComplianceTestAssessmentStatusId = 0
// Pass. The control or test passed.
const ComplianceTest_AssessmentStatus_Pass ComplianceTestAssessmentStatusId = 1
// Warning. The assessment did not yield a definitive result.
const ComplianceTest_AssessmentStatus_Warning ComplianceTestAssessmentStatusId = 2
// Fail. The control or test failed.
const ComplianceTest_AssessmentStatus_Fail ComplianceTestAssessmentStatusId = 3
// NotAssessed. The control or test has not been assessed.
const ComplianceTest_AssessmentStatus_NotAssessed ComplianceTestAssessmentStatusId = 4
// NotApplicable. The control or test is not applicable.
const ComplianceTest_AssessmentStatus_NotApplicable ComplianceTestAssessmentStatusId = 5
// Other. The assessment status is not mapped. See the <code>assessment_status</code> attribute, which contains a data source specific value.
const ComplianceTest_AssessmentStatus_Other ComplianceTestAssessmentStatusId = 99

// ComplianceStatusId Values
// Status ID. The normalized status identifier of the compliance check.

// Unknown. The status is unknown.
const Compliance_Status_Unknown ComplianceStatusId = 0
// Pass. The compliance check passed for all the evaluated resources.
const Compliance_Status_Pass ComplianceStatusId = 1
// Warning. The compliance check did not yield a result due to missing information.
const Compliance_Status_Warning ComplianceStatusId = 2
// Fail. The compliance check failed for at least one of the evaluated resources.
const Compliance_Status_Fail ComplianceStatusId = 3
// Other. The status is not mapped. See the <code>status</code> attribute, which contains a data source specific value.
const Compliance_Status_Other ComplianceStatusId = 99

// ConversationTypeId Values
// Type ID. The normalized conversation type identifier.

// Unknown. The type is unknown.
const Conversation_Type_Unknown ConversationTypeId = 0
// Channel. A team-based group conversation, e.g. a Teams channel or Slack channel.
const Conversation_Type_Channel ConversationTypeId = 1
// DirectMessage. A 1:1 private conversation between two users.
const Conversation_Type_DirectMessage ConversationTypeId = 2
// GroupChat. A group conversation among more than two users, without a team scope.
const Conversation_Type_GroupChat ConversationTypeId = 3
// AISession. An AI assistant session, e.g. a Microsoft 365 Copilot interaction history.
const Conversation_Type_AISession ConversationTypeId = 4
// Other. The conversation type is not mapped. See the type attribute for the data source specific value.
const Conversation_Type_Other ConversationTypeId = 99

// CvssDepth Values
// CVSS Depth. The CVSS depth represents a depth of the equation used to calculate CVSS score.

// Base
const Cvss_Depth_Base CvssDepth = "Base"
// Environmental
const Cvss_Depth_Environmental CvssDepth = "Environmental"
// Temporal
const Cvss_Depth_Temporal CvssDepth = "Temporal"

// DataClassificationCategoryId Values
// Category ID. The normalized identifier of the data classification category.

// Unknown. The type is not mapped. See the <code>data_type</code> attribute, which contains a data source specific value.
const DataClassification_Category_Unknown DataClassificationCategoryId = 0
// Personal. Any Personally Identifiable Information (PII), Electronic Personal Health Information (ePHI), or similarly personal information. E.g., full name, home address, date of birth, etc.
const DataClassification_Category_Personal DataClassificationCategoryId = 1
// Governmental. Any sensitive government identification number related to a person or other classified material. E.g., Passport numbers, driver license numbers, business identification, taxation identifiers, etc.
const DataClassification_Category_Governmental DataClassificationCategoryId = 2
// Financial. Any financially-related sensitive information or Cardholder Data (CHD). E.g., banking account numbers, credit card numbers, International Banking Account Numbers (IBAN), SWIFT codes, etc.
const DataClassification_Category_Financial DataClassificationCategoryId = 3
// Business. Any business-specific sensitive data such as intellectual property, trademarks, copyrights, human resource data, Board of Directors meeting minutes, and similar.
const DataClassification_Category_Business DataClassificationCategoryId = 4
// MilitaryandLawEnforcement. Any mission-specific sensitive data for military, law enforcement, or other government agencies such as specifically classified data, weapon systems information, or other planning data.
const DataClassification_Category_MilitaryandLawEnforcement DataClassificationCategoryId = 5
// Security. Any sensitive security-related data such as passwords, passkeys, IP addresses, API keys, credentials and similar secrets. E.g., AWS Access Secret Key, SaaS API Keys, user passwords, database credentials, etc.
const DataClassification_Category_Security DataClassificationCategoryId = 6
// Other. Any other type of data classification or a multi-variate classification made up of several other classification categories.
const DataClassification_Category_Other DataClassificationCategoryId = 99

// DataClassificationConfidentialityId Values
// Confidentiality ID. The normalized identifier of the file content confidentiality indicator.

// Unknown. The confidentiality is unknown.
const DataClassification_Confidentiality_Unknown DataClassificationConfidentialityId = 0
// NotConfidential
const DataClassification_Confidentiality_NotConfidential DataClassificationConfidentialityId = 1
// Confidential
const DataClassification_Confidentiality_Confidential DataClassificationConfidentialityId = 2
// Secret
const DataClassification_Confidentiality_Secret DataClassificationConfidentialityId = 3
// TopSecret
const DataClassification_Confidentiality_TopSecret DataClassificationConfidentialityId = 4
// Private
const DataClassification_Confidentiality_Private DataClassificationConfidentialityId = 5
// Restricted
const DataClassification_Confidentiality_Restricted DataClassificationConfidentialityId = 6
// Other. The confidentiality is not mapped. See the <code>confidentiality</code> attribute, which contains a data source specific value.
const DataClassification_Confidentiality_Other DataClassificationConfidentialityId = 99

// DataClassificationStatusId Values
// Status ID. The normalized status identifier of the classification job.

// Unknown. The status is unknown.
const DataClassification_Status_Unknown DataClassificationStatusId = 0
// Complete. The classification job completed for the evaluated resource.
const DataClassification_Status_Complete DataClassificationStatusId = 1
// Partial. The classification job partially completed for the evaluated resource.
const DataClassification_Status_Partial DataClassificationStatusId = 2
// Fail. The classification job failed for the evaluated resource.
const DataClassification_Status_Fail DataClassificationStatusId = 3
// Other. The classification job type id is not mapped.
const DataClassification_Status_Other DataClassificationStatusId = 99

// DataSecurityCategoryId Values
// Category ID. The normalized identifier of the data classification category.

// Unknown. The type is not mapped. See the <code>data_type</code> attribute, which contains a data source specific value.
const DataSecurity_Category_Unknown DataSecurityCategoryId = 0
// Personal. Any Personally Identifiable Information (PII), Electronic Personal Health Information (ePHI), or similarly personal information. E.g., full name, home address, date of birth, etc.
const DataSecurity_Category_Personal DataSecurityCategoryId = 1
// Governmental. Any sensitive government identification number related to a person or other classified material. E.g., Passport numbers, driver license numbers, business identification, taxation identifiers, etc.
const DataSecurity_Category_Governmental DataSecurityCategoryId = 2
// Financial. Any financially-related sensitive information or Cardholder Data (CHD). E.g., banking account numbers, credit card numbers, International Banking Account Numbers (IBAN), SWIFT codes, etc.
const DataSecurity_Category_Financial DataSecurityCategoryId = 3
// Business. Any business-specific sensitive data such as intellectual property, trademarks, copyrights, human resource data, Board of Directors meeting minutes, and similar.
const DataSecurity_Category_Business DataSecurityCategoryId = 4
// MilitaryandLawEnforcement. Any mission-specific sensitive data for military, law enforcement, or other government agencies such as specifically classified data, weapon systems information, or other planning data.
const DataSecurity_Category_MilitaryandLawEnforcement DataSecurityCategoryId = 5
// Security. Any sensitive security-related data such as passwords, passkeys, IP addresses, API keys, credentials and similar secrets. E.g., AWS Access Secret Key, SaaS API Keys, user passwords, database credentials, etc.
const DataSecurity_Category_Security DataSecurityCategoryId = 6
// Other. Any other type of data classification or a multi-variate classification made up of several other classification categories.
const DataSecurity_Category_Other DataSecurityCategoryId = 99

// DataSecurityConfidentialityId Values
// Confidentiality ID. The normalized identifier of the file content confidentiality indicator.

// Unknown. The confidentiality is unknown.
const DataSecurity_Confidentiality_Unknown DataSecurityConfidentialityId = 0
// NotConfidential
const DataSecurity_Confidentiality_NotConfidential DataSecurityConfidentialityId = 1
// Confidential
const DataSecurity_Confidentiality_Confidential DataSecurityConfidentialityId = 2
// Secret
const DataSecurity_Confidentiality_Secret DataSecurityConfidentialityId = 3
// TopSecret
const DataSecurity_Confidentiality_TopSecret DataSecurityConfidentialityId = 4
// Private
const DataSecurity_Confidentiality_Private DataSecurityConfidentialityId = 5
// Restricted
const DataSecurity_Confidentiality_Restricted DataSecurityConfidentialityId = 6
// Other. The confidentiality is not mapped. See the <code>confidentiality</code> attribute, which contains a data source specific value.
const DataSecurity_Confidentiality_Other DataSecurityConfidentialityId = 99

// DataSecurityDataLifecycleStateId Values
// Data Lifecycle State ID. The stage or state that the data was in when it was assessed or scanned by a data security tool.

// Unknown. The data lifecycle state is unknown.
const DataSecurity_DataLifecycleState_Unknown DataSecurityDataLifecycleStateId = 0
// Dataat_Rest. The data was stored on physical or logical media and was not actively moving through the network nor was being processed. E.g., data stored in a database, PDF files in a file share, or EHR records in object storage.
const DataSecurity_DataLifecycleState_Dataat_Rest DataSecurityDataLifecycleStateId = 1
// Datain_Transit. The data was actively moving through the network or from one physical or logical location to another. E.g., emails being send, data replication or Change Data Capture (CDC) streams, or sensitive data processed on an API.
const DataSecurity_DataLifecycleState_Datain_Transit DataSecurityDataLifecycleStateId = 2
// Datain_Use. The data was being processed, accessed, or read by a system, making it active in memory or CPU. E.g., sensitive data in a Business Intelligence tool, ePHI being processed in an EHR application or a user viewing data stored in a spreadsheet or PDF.
const DataSecurity_DataLifecycleState_Datain_Use DataSecurityDataLifecycleStateId = 3
// Other. The data lifecycle state is not mapped. See the <code>data_lifecycle_state</code> attribute, which contains a data source specific value.
const DataSecurity_DataLifecycleState_Other DataSecurityDataLifecycleStateId = 99

// DataSecurityDetectionSystemId Values
// Detection System ID. The type of data security tool or system that the finding, detection, or alert originated from.

// Unknown. The type is not mapped. See the <code>detection_system</code> attribute, which contains a data source specific value.
const DataSecurity_DetectionSystem_Unknown DataSecurityDetectionSystemId = 0
// Endpoint. A dedicated agent or sensor installed on a device, either a dedicated data security tool or an Endpoint Detection & Response (EDR) tool that can detect sensitive data and/or enforce data security policies. E.g., Forcepoint DLP, Symantec DLP, Microsoft Defender for Endpoint (MDE).
const DataSecurity_DetectionSystem_Endpoint DataSecurityDetectionSystemId = 1
// DLPGateway. A Data Loss Prevention (DLP) gateway that is positioned in-line of an information store such as a network share, a database, or otherwise that can detect sensitive data and/or enforce data security policies.
const DataSecurity_DetectionSystem_DLPGateway DataSecurityDetectionSystemId = 2
// MobileDeviceManagement. A Mobile Device Management (MDM) or Enterprise Mobility Management (EMM) tool that can detect sensitive data and/or enforce data security policies on mobile devices (e.g., cellphones, tablets, End User Devices [EUDs]).
const DataSecurity_DetectionSystem_MobileDeviceManagement DataSecurityDetectionSystemId = 3
// DataDiscovery_Classification. A tool that actively identifies and classifies sensitive data in digital media and information stores in accordance with a policy or automated functionality. E.g, Amazon Macie, Microsoft Purview.
const DataSecurity_DetectionSystem_DataDiscovery_Classification DataSecurityDetectionSystemId = 4
// SecureWebGateway. A Secure Web Gateway (SWG) is any tool that can detect sensitive data and/or enforce data security policies at a network-edge such as within a proxy or firewall service.
const DataSecurity_DetectionSystem_SecureWebGateway DataSecurityDetectionSystemId = 5
// SecureEmailGateway. A Secure Email Gateway (SEG) is any tool that can detect sensitive data and/or enforce data security policies within email systems. E.g., Microsoft Defender for Office, Google Workspaces.
const DataSecurity_DetectionSystem_SecureEmailGateway DataSecurityDetectionSystemId = 6
// DigitalRightsManagement. A Digital Rights Management (DRM) or a dedicated Information Rights Management (IRM) are tools which can detect sensitive data and/or enforce data security policies on digital media via policy or user access rights.
const DataSecurity_DetectionSystem_DigitalRightsManagement DataSecurityDetectionSystemId = 7
// CloudAccessSecurityBroker. A Cloud Access Security Broker (CASB) that can detect sensitive data and/or enforce data security policies in-line to cloud systems such as the public cloud or Software-as-a-Service (SaaS) tool. E.g., Forcepoint CASB, SkyHigh Security.
const DataSecurity_DetectionSystem_CloudAccessSecurityBroker DataSecurityDetectionSystemId = 8
// DatabaseActivityMonitoring. A Database Activity Monitoring (DAM) tool that can detect sensitive data and/or enforce data security policies as part of a dedicated database or warehouse monitoring solution.
const DataSecurity_DetectionSystem_DatabaseActivityMonitoring DataSecurityDetectionSystemId = 9
// Application_LevelDLP. A built in Data Loss Prevention (DLP) or other data security capability within a tool or platform such as an Enterprise Resource Planning (ERP) or Customer Relations Management (CRM) tool that can detect sensitive data and/or enforce data security policies.
const DataSecurity_DetectionSystem_Application_LevelDLP DataSecurityDetectionSystemId = 10
// DeveloperSecurity. Any Developer Security tool such as an Infrastructure-as-Code (IAC) security scanner, Secrets Detection, or Secure Software Development Lifecycle (SSDLC) tool that can detect sensitive data and/or enforce data security policies. E.g., TruffleHog, GitGuardian, Git-Secrets.
const DataSecurity_DetectionSystem_DeveloperSecurity DataSecurityDetectionSystemId = 11
// DataSecurityPostureManagement. A Data Security Posture Management (DSPM) tool is a continuous monitoring and data discovery solution that can detect sensitive data and/or enforce data security policies for local and cloud environments. E.g., Cyera, Sentra, IBM Polar Security.
const DataSecurity_DetectionSystem_DataSecurityPostureManagement DataSecurityDetectionSystemId = 12
// Other. Any other type of detection system or a multi-variate system made up of several other systems.
const DataSecurity_DetectionSystem_Other DataSecurityDetectionSystemId = 99

// DataSecurityStatusId Values
// Status ID. The normalized status identifier of the classification job.

// Unknown. The status is unknown.
const DataSecurity_Status_Unknown DataSecurityStatusId = 0
// Complete. The classification job completed for the evaluated resource.
const DataSecurity_Status_Complete DataSecurityStatusId = 1
// Partial. The classification job partially completed for the evaluated resource.
const DataSecurity_Status_Partial DataSecurityStatusId = 2
// Fail. The classification job failed for the evaluated resource.
const DataSecurity_Status_Fail DataSecurityStatusId = 3
// Other. The classification job type id is not mapped.
const DataSecurity_Status_Other DataSecurityStatusId = 99

// DatabaseTypeId Values
// Type ID. The normalized identifier of the database type.

// Unknown. The type is unknown.
const Database_Type_Unknown DatabaseTypeId = 0
// Relational
const Database_Type_Relational DatabaseTypeId = 1
// Network
const Database_Type_Network DatabaseTypeId = 2
// ObjectOriented
const Database_Type_ObjectOriented DatabaseTypeId = 3
// Centralized
const Database_Type_Centralized DatabaseTypeId = 4
// Operational
const Database_Type_Operational DatabaseTypeId = 5
// NoSQL
const Database_Type_NoSQL DatabaseTypeId = 6
// Vector
const Database_Type_Vector DatabaseTypeId = 7
// KnowledgeGraph
const Database_Type_KnowledgeGraph DatabaseTypeId = 8
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Database_Type_Other DatabaseTypeId = 99

// DatabucketTypeId Values
// Type ID. The normalized identifier of the databucket type.

// Unknown. The type is unknown.
const Databucket_Type_Unknown DatabucketTypeId = 0
// S3
const Databucket_Type_S3 DatabucketTypeId = 1
// AzureBlob
const Databucket_Type_AzureBlob DatabucketTypeId = 2
// GCPBucket
const Databucket_Type_GCPBucket DatabucketTypeId = 3
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Databucket_Type_Other DatabucketTypeId = 99

// DeviceHwInfoCpuArchitectureId Values
// CPU Architecture ID. The normalized identifier of the CPU architecture.

// Unknown. The CPU architecture is unknown.
const DeviceHwInfo_CpuArchitecture_Unknown DeviceHwInfoCpuArchitectureId = 0
// x86. CPU uses the x86 ISA. For bitness, refer to <code>cpu_bits</code>.
const DeviceHwInfo_CpuArchitecture_x86 DeviceHwInfoCpuArchitectureId = 1
// ARM. CPU uses the ARM ISA. For bitness, refer to <code>cpu_bits</code>.
const DeviceHwInfo_CpuArchitecture_ARM DeviceHwInfoCpuArchitectureId = 2
// RISC_V. CPU uses the RISC-V ISA. For bitness, refer to <code>cpu_bits</code>.
const DeviceHwInfo_CpuArchitecture_RISC_V DeviceHwInfoCpuArchitectureId = 3
// Other. The CPU architecture is not mapped. See the <code>cpu_architecture</code> attribute, which contains a data source specific value.
const DeviceHwInfo_CpuArchitecture_Other DeviceHwInfoCpuArchitectureId = 99

// DeviceRiskLevelId Values
// Risk Level ID. The normalized risk level id.

// Info
const Device_RiskLevel_Info DeviceRiskLevelId = 0
// Low
const Device_RiskLevel_Low DeviceRiskLevelId = 1
// Medium
const Device_RiskLevel_Medium DeviceRiskLevelId = 2
// High
const Device_RiskLevel_High DeviceRiskLevelId = 3
// Critical
const Device_RiskLevel_Critical DeviceRiskLevelId = 4
// Other. The risk level is not mapped. See the <code>risk_level</code> attribute, which contains a data source specific value.
const Device_RiskLevel_Other DeviceRiskLevelId = 99

// DeviceTypeId Values
// Type ID. The device type ID.

// Unknown. The type is unknown.
const Device_Type_Unknown DeviceTypeId = 0
// Server. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Server/'>server</a>.
const Device_Type_Server DeviceTypeId = 1
// Desktop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:DesktopComputer/'>desktop computer</a>.
const Device_Type_Desktop DeviceTypeId = 2
// Laptop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:LaptopComputer/'>laptop computer</a>.
const Device_Type_Laptop DeviceTypeId = 3
// Tablet. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:TabletComputer/'>tablet computer</a>.
const Device_Type_Tablet DeviceTypeId = 4
// Mobile. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:MobilePhone/'>mobile phone</a>.
const Device_Type_Mobile DeviceTypeId = 5
// Virtual. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:VirtualizationSoftware/'>virtual machine</a>.
const Device_Type_Virtual DeviceTypeId = 6
// IOT. An <a target='_blank' href='https://www.techtarget.com/iotagenda/definition/IoT-device'>IOT (Internet of Things) device</a>.
const Device_Type_IOT DeviceTypeId = 7
// Browser. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Browser/'>web browser</a>.
const Device_Type_Browser DeviceTypeId = 8
// Firewall. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Firewall/'>networking firewall</a>.
const Device_Type_Firewall DeviceTypeId = 9
// Switch. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Switch/'>networking switch</a>.
const Device_Type_Switch DeviceTypeId = 10
// Hub. A <a target='_blank' href='https://en.wikipedia.org/wiki/Ethernet_hub'>networking hub</a>.
const Device_Type_Hub DeviceTypeId = 11
// Router. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Router/'>networking router</a>.
const Device_Type_Router DeviceTypeId = 12
// IDS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionDetectionSystem/'>intrusion detection system</a>.
const Device_Type_IDS DeviceTypeId = 13
// IPS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionPreventionSystem/'>intrusion prevention system</a>.
const Device_Type_IPS DeviceTypeId = 14
// LoadBalancer. A <a target='_blank' href='https://en.wikipedia.org/wiki/Load_balancing_(computing)'>Load Balancer device.</a>
const Device_Type_LoadBalancer DeviceTypeId = 15
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Device_Type_Other DeviceTypeId = 99

// DigitalSignatureAlgorithmId Values
// Algorithm ID. The identifier of the normalized digital signature algorithm.

// Unknown. The algorithm is unknown.
const DigitalSignature_Algorithm_Unknown DigitalSignatureAlgorithmId = 0
// DSA. Digital Signature Algorithm (DSA).
const DigitalSignature_Algorithm_DSA DigitalSignatureAlgorithmId = 1
// RSA. Rivest-Shamir-Adleman (RSA) Algorithm.
const DigitalSignature_Algorithm_RSA DigitalSignatureAlgorithmId = 2
// ECDSA. Elliptic Curve Digital Signature Algorithm.
const DigitalSignature_Algorithm_ECDSA DigitalSignatureAlgorithmId = 3
// Authenticode. Microsoft Authenticode Digital Signature Algorithm.
const DigitalSignature_Algorithm_Authenticode DigitalSignatureAlgorithmId = 4
// Other. The algorithm is not mapped. See the <code>algorithm</code> attribute, which contains a data source specific value.
const DigitalSignature_Algorithm_Other DigitalSignatureAlgorithmId = 99

// DigitalSignatureStateId Values
// State ID. The normalized identifier of the signature state.

// Unknown. The state is unknown.
const DigitalSignature_State_Unknown DigitalSignatureStateId = 0
// Valid. The digital signature is valid.
const DigitalSignature_State_Valid DigitalSignatureStateId = 1
// Expired. The digital signature is invalid because its timestamp does not fall within the certificate's validity period.
const DigitalSignature_State_Expired DigitalSignatureStateId = 2
// Revoked. The digital signature is invalid due to certificate revocation.
const DigitalSignature_State_Revoked DigitalSignatureStateId = 3
// Suspended. The digital signature is invalid due to certificate suspension.
const DigitalSignature_State_Suspended DigitalSignatureStateId = 4
// Pending. The digital signature state is pending.
const DigitalSignature_State_Pending DigitalSignatureStateId = 5
// Untrusted. The digital signature is invalid because the certificate is rooted in an untrusted CA or is an untrusted self-signed certificate.
const DigitalSignature_State_Untrusted DigitalSignatureStateId = 6
// Distrusted. The digital signature is invalid because the certificate is explicitly distrusted. Note that whereas revocation is global, distrust reflects local IT/security policy.
const DigitalSignature_State_Distrusted DigitalSignatureStateId = 7
// WrongUsage. The digital signature is invalid because the certificate is not intended for code signing purposes.
const DigitalSignature_State_WrongUsage DigitalSignatureStateId = 8
// Bad. The digital signature is cryptographically invalid, e.g. a mismatched digest. This indicates possible tampering.
const DigitalSignature_State_Bad DigitalSignatureStateId = 9
// Broken. The digital signature is malformed and could not be processed.
const DigitalSignature_State_Broken DigitalSignatureStateId = 10
// Other. The state is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const DigitalSignature_State_Other DigitalSignatureStateId = 99

// DnsAnswerFlagIds Values
// DNS Header Flags. The list of DNS answer header flag IDs.

// Unknown. The flag is unknown.
const DnsAnswer_FlagIds_Unknown DnsAnswerFlagIds = 0
// AuthoritativeAnswer
const DnsAnswer_FlagIds_AuthoritativeAnswer DnsAnswerFlagIds = 1
// TruncatedResponse
const DnsAnswer_FlagIds_TruncatedResponse DnsAnswerFlagIds = 2
// RecursionDesired
const DnsAnswer_FlagIds_RecursionDesired DnsAnswerFlagIds = 3
// RecursionAvailable
const DnsAnswer_FlagIds_RecursionAvailable DnsAnswerFlagIds = 4
// AuthenticData
const DnsAnswer_FlagIds_AuthenticData DnsAnswerFlagIds = 5
// CheckingDisabled
const DnsAnswer_FlagIds_CheckingDisabled DnsAnswerFlagIds = 6
// Other. The flag is not mapped. See the <code>flags</code> attribute, which contains a data source specific value.
const DnsAnswer_FlagIds_Other DnsAnswerFlagIds = 99

// DnsQueryOpcodeId Values
// DNS Opcode ID. The DNS opcode ID specifies the normalized query message type as defined in <a target='_blank' href='https://www.rfc-editor.org/rfc/rfc5395.html'>RFC-5395</a>.

// Query. Standard query
const DnsQuery_Opcode_Query DnsQueryOpcodeId = 0
// InverseQuery. Inverse query, obsolete
const DnsQuery_Opcode_InverseQuery DnsQueryOpcodeId = 1
// Status. Server status request
const DnsQuery_Opcode_Status DnsQueryOpcodeId = 2
// Reserved. Reserved, not used
const DnsQuery_Opcode_Reserved DnsQueryOpcodeId = 3
// Notify. Zone change notification
const DnsQuery_Opcode_Notify DnsQueryOpcodeId = 4
// Update. Dynamic DNS update
const DnsQuery_Opcode_Update DnsQueryOpcodeId = 5
// DSOMessage. DNS Stateful Operations (DSO)
const DnsQuery_Opcode_DSOMessage DnsQueryOpcodeId = 6
// Other. The DNS Opcode is not defined by the RFC. See the <code>opcode</code> attribute, which contains a data source specific value.
const DnsQuery_Opcode_Other DnsQueryOpcodeId = 99

// DomainContactTypeId Values
// Domain Contact Type ID. The normalized domain contact type ID.

// Unknown. The type is unknown.
const DomainContact_Type_Unknown DomainContactTypeId = 0
// Registrant. The contact information provided is for the domain registrant.
const DomainContact_Type_Registrant DomainContactTypeId = 1
// Administrative. The contact information provided is for the domain administrator.
const DomainContact_Type_Administrative DomainContactTypeId = 2
// Technical. The contact information provided is for the domain technical lead.
const DomainContact_Type_Technical DomainContactTypeId = 3
// Billing. The contact information provided is for the domain billing lead.
const DomainContact_Type_Billing DomainContactTypeId = 4
// Abuse. The contact information provided is for the domain abuse contact.
const DomainContact_Type_Abuse DomainContactTypeId = 5
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const DomainContact_Type_Other DomainContactTypeId = 99

// EncryptionDetailsAlgorithmId Values
// Encryption Algorithm ID. The encryption algorithm used.

// Unknown. The algorithm is unknown.
const EncryptionDetails_Algorithm_Unknown EncryptionDetailsAlgorithmId = 0
// DES. Data Encryption Standard Algorithm
const EncryptionDetails_Algorithm_DES EncryptionDetailsAlgorithmId = 1
// TripleDES. Triple Data Encryption Standard Algorithm
const EncryptionDetails_Algorithm_TripleDES EncryptionDetailsAlgorithmId = 2
// AES. Advanced Encryption Standard Algorithm.
const EncryptionDetails_Algorithm_AES EncryptionDetailsAlgorithmId = 3
// RSA. Rivest-Shamir-Adleman Algorithm
const EncryptionDetails_Algorithm_RSA EncryptionDetailsAlgorithmId = 4
// ECC. Elliptic Curve Cryptography Algorithm
const EncryptionDetails_Algorithm_ECC EncryptionDetailsAlgorithmId = 5
// SM2. ShangMi Cryptographic Algorithm
const EncryptionDetails_Algorithm_SM2 EncryptionDetailsAlgorithmId = 6
// Other. The algorithm is not mapped. See the <code>algorithm</code> attribute, which contains a data source specific value.
const EncryptionDetails_Algorithm_Other EncryptionDetailsAlgorithmId = 99

// EndpointTypeId Values
// Type ID. The endpoint type ID.

// Unknown. The type is unknown.
const Endpoint_Type_Unknown EndpointTypeId = 0
// Server. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Server/'>server</a>.
const Endpoint_Type_Server EndpointTypeId = 1
// Desktop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:DesktopComputer/'>desktop computer</a>.
const Endpoint_Type_Desktop EndpointTypeId = 2
// Laptop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:LaptopComputer/'>laptop computer</a>.
const Endpoint_Type_Laptop EndpointTypeId = 3
// Tablet. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:TabletComputer/'>tablet computer</a>.
const Endpoint_Type_Tablet EndpointTypeId = 4
// Mobile. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:MobilePhone/'>mobile phone</a>.
const Endpoint_Type_Mobile EndpointTypeId = 5
// Virtual. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:VirtualizationSoftware/'>virtual machine</a>.
const Endpoint_Type_Virtual EndpointTypeId = 6
// IOT. An <a target='_blank' href='https://www.techtarget.com/iotagenda/definition/IoT-device'>IOT (Internet of Things) device</a>.
const Endpoint_Type_IOT EndpointTypeId = 7
// Browser. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Browser/'>web browser</a>.
const Endpoint_Type_Browser EndpointTypeId = 8
// Firewall. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Firewall/'>networking firewall</a>.
const Endpoint_Type_Firewall EndpointTypeId = 9
// Switch. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Switch/'>networking switch</a>.
const Endpoint_Type_Switch EndpointTypeId = 10
// Hub. A <a target='_blank' href='https://en.wikipedia.org/wiki/Ethernet_hub'>networking hub</a>.
const Endpoint_Type_Hub EndpointTypeId = 11
// Router. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Router/'>networking router</a>.
const Endpoint_Type_Router EndpointTypeId = 12
// IDS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionDetectionSystem/'>intrusion detection system</a>.
const Endpoint_Type_IDS EndpointTypeId = 13
// IPS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionPreventionSystem/'>intrusion prevention system</a>.
const Endpoint_Type_IPS EndpointTypeId = 14
// LoadBalancer. A <a target='_blank' href='https://en.wikipedia.org/wiki/Load_balancing_(computing)'>Load Balancer device.</a>
const Endpoint_Type_LoadBalancer EndpointTypeId = 15
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Endpoint_Type_Other EndpointTypeId = 99

// EnrollmentStateId Values
// State ID. The normalized identifier of the enrollment progress state.

// Unknown. The state is unknown.
const Enrollment_State_Unknown EnrollmentStateId = 0
// Assigned. The enrollment is assigned but not started.
const Enrollment_State_Assigned EnrollmentStateId = 1
// Started. The learner has started the enrollment.
const Enrollment_State_Started EnrollmentStateId = 2
// Completed. The enrollment is completed.
const Enrollment_State_Completed EnrollmentStateId = 3
// Overdue. The enrollment is overdue.
const Enrollment_State_Overdue EnrollmentStateId = 4
// Expired. The enrollment has expired.
const Enrollment_State_Expired EnrollmentStateId = 5
// Waived. The enrollment was waived.
const Enrollment_State_Waived EnrollmentStateId = 6
// Failed. The learner failed a scored enrollment.
const Enrollment_State_Failed EnrollmentStateId = 7
// Other. The state is not mapped. See the <code>state</code> attribute for the data source specific value.
const Enrollment_State_Other EnrollmentStateId = 99

// EvidencesVerdictId Values
// Verdict ID. The normalized verdict (or status) ID of the evidence associated with the security detection. For example, Microsoft Graph Security Alerts contain a <code>verdict</code> enumeration for each type of <code>evidence</code> associated with the Alert. This is typically set by an automated investigation process or an analyst/investigator assigned to the finding.

// Unknown. The type is unknown.
const Evidences_Verdict_Unknown EvidencesVerdictId = 0
// FalsePositive. The verdict for the evidence has been identified as a False Positive.
const Evidences_Verdict_FalsePositive EvidencesVerdictId = 1
// TruePositive. The verdict for the evidence has been identified as a True Positive.
const Evidences_Verdict_TruePositive EvidencesVerdictId = 2
// Disregard. The verdict for the evidence is that is should be Disregarded.
const Evidences_Verdict_Disregard EvidencesVerdictId = 3
// Suspicious. The verdict for the evidence is that the behavior has been identified as Suspicious.
const Evidences_Verdict_Suspicious EvidencesVerdictId = 4
// Benign. The verdict for the evidence is that the behavior has been identified as Benign.
const Evidences_Verdict_Benign EvidencesVerdictId = 5
// Test. The evidence is part of a Test, or other sanctioned behavior(s).
const Evidences_Verdict_Test EvidencesVerdictId = 6
// InsufficientData. There is insufficient data to render a verdict on the evidence.
const Evidences_Verdict_InsufficientData EvidencesVerdictId = 7
// SecurityRisk. The verdict for the evidence is that the behavior has been identified as a Security Risk.
const Evidences_Verdict_SecurityRisk EvidencesVerdictId = 8
// ManagedExternally. The verdict for the evidence is Managed Externally, such as in a case management tool.
const Evidences_Verdict_ManagedExternally EvidencesVerdictId = 9
// Duplicate. This evidence duplicates existing evidence related to this finding.
const Evidences_Verdict_Duplicate EvidencesVerdictId = 10
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Evidences_Verdict_Other EvidencesVerdictId = 99

// FileConfidentialityId Values
// Confidentiality ID. The normalized identifier of the file content confidentiality indicator.

// Unknown. The confidentiality is unknown.
const File_Confidentiality_Unknown FileConfidentialityId = 0
// NotConfidential
const File_Confidentiality_NotConfidential FileConfidentialityId = 1
// Confidential
const File_Confidentiality_Confidential FileConfidentialityId = 2
// Secret
const File_Confidentiality_Secret FileConfidentialityId = 3
// TopSecret
const File_Confidentiality_TopSecret FileConfidentialityId = 4
// Private
const File_Confidentiality_Private FileConfidentialityId = 5
// Restricted
const File_Confidentiality_Restricted FileConfidentialityId = 6
// Other. The confidentiality is not mapped. See the <code>confidentiality</code> attribute, which contains a data source specific value.
const File_Confidentiality_Other FileConfidentialityId = 99

// FileDriveTypeId Values
// Drive Type ID. Identifies the type of a disk drive, i.e. fixed, removable, etc.

// Unknown. The drive type is unknown.
const File_DriveType_Unknown FileDriveTypeId = 0
// Removable. The drive has removable media; for example, a floppy drive, thumb drive, or flash card reader.
const File_DriveType_Removable FileDriveTypeId = 1
// Fixed. The drive has fixed media; for example, a hard disk drive or flash drive.
const File_DriveType_Fixed FileDriveTypeId = 2
// Remote. The drive is a remote (network) drive.
const File_DriveType_Remote FileDriveTypeId = 3
// CD_ROM. The drive is a CD-ROM drive.
const File_DriveType_CD_ROM FileDriveTypeId = 4
// RAMDisk. The drive is a RAM disk.
const File_DriveType_RAMDisk FileDriveTypeId = 5
// Other. The drive type is not mapped. See the <code>drive_type</code> attribute, which contains a data source specific value.
const File_DriveType_Other FileDriveTypeId = 99

// FileTypeId Values
// Type ID. The file type ID. Note the distinction between a <code>Regular File</code> and an <code>Executable File</code>. If the distinction is not known, or not indicated by the log, use <code>Regular File</code>. In this case, it should not be assumed that a Regular File is not executable.

// Unknown. The type is unknown.
const File_Type_Unknown FileTypeId = 0
// RegularFile
const File_Type_RegularFile FileTypeId = 1
// Folder
const File_Type_Folder FileTypeId = 2
// CharacterDevice
const File_Type_CharacterDevice FileTypeId = 3
// BlockDevice
const File_Type_BlockDevice FileTypeId = 4
// LocalSocket
const File_Type_LocalSocket FileTypeId = 5
// NamedPipe
const File_Type_NamedPipe FileTypeId = 6
// SymbolicLink
const File_Type_SymbolicLink FileTypeId = 7
// ExecutableFile
const File_Type_ExecutableFile FileTypeId = 8
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const File_Type_Other FileTypeId = 99

// FingerprintAlgorithmId Values
// Algorithm ID. The identifier of the normalized algorithm or scheme, which was used to create the fingerprint.

// Unknown. The algorithm is unknown.
const Fingerprint_Algorithm_Unknown FingerprintAlgorithmId = 0
// MD5. MD5 message-digest algorithm producing a 128-bit (16-byte) hash value.
const Fingerprint_Algorithm_MD5 FingerprintAlgorithmId = 1
// SHA_1. Secure Hash Algorithm 1 producing a 160-bit (20-byte) hash value.
const Fingerprint_Algorithm_SHA_1 FingerprintAlgorithmId = 2
// SHA_256. Secure Hash Algorithm 2 producing a 256-bit (32-byte) hash value.
const Fingerprint_Algorithm_SHA_256 FingerprintAlgorithmId = 3
// SHA_512. Secure Hash Algorithm 2 producing a 512-bit (64-byte) hash value.
const Fingerprint_Algorithm_SHA_512 FingerprintAlgorithmId = 4
// CTPH. The ssdeep generated fuzzy checksum. Also known as Context Triggered Piecewise Hash (CTPH).
const Fingerprint_Algorithm_CTPH FingerprintAlgorithmId = 5
// TLSH. The TLSH fuzzy hashing algorithm.
const Fingerprint_Algorithm_TLSH FingerprintAlgorithmId = 6
// quickXorHash. Microsoft simple non-cryptographic hash algorithm that works by XORing the bytes in a circular-shifting fashion.
const Fingerprint_Algorithm_quickXorHash FingerprintAlgorithmId = 7
// SHA_224. Secure Hash Algorithm 2 producing a 224-bit (28-byte) hash value.
const Fingerprint_Algorithm_SHA_224 FingerprintAlgorithmId = 8
// SHA_384. Secure Hash Algorithm 2 producing a 384-bit (48-byte) hash value.
const Fingerprint_Algorithm_SHA_384 FingerprintAlgorithmId = 9
// SHA_512_224. Secure Hash Algorithm 2 producing a 512-bit (64-byte) hash value truncated to a 224-bit (28-byte) hash value.
const Fingerprint_Algorithm_SHA_512_224 FingerprintAlgorithmId = 10
// SHA_512_256. Secure Hash Algorithm 2 producing a 512-bit (64-byte) hash value truncated to a 256-bit (32-byte) hash value.
const Fingerprint_Algorithm_SHA_512_256 FingerprintAlgorithmId = 11
// SHA3_224. Secure Hash Algorithm 3 producing a 224-bit (28-byte) hash value.
const Fingerprint_Algorithm_SHA3_224 FingerprintAlgorithmId = 12
// SHA3_256. Secure Hash Algorithm 3 producing a 256-bit (32-byte) hash value.
const Fingerprint_Algorithm_SHA3_256 FingerprintAlgorithmId = 13
// SHA3_384. Secure Hash Algorithm 3 producing a 384-bit (48-byte) hash value.
const Fingerprint_Algorithm_SHA3_384 FingerprintAlgorithmId = 14
// SHA3_512. Secure Hash Algorithm 3 producing a 512-bit (64-byte) hash value.
const Fingerprint_Algorithm_SHA3_512 FingerprintAlgorithmId = 15
// xxHashH364_bit. xxHash H3 producing a 64-bit hash value.
const Fingerprint_Algorithm_xxHashH364_bit FingerprintAlgorithmId = 16
// xxHashH3128_bit. xxHash H3 producing a 128-bit hash value.
const Fingerprint_Algorithm_xxHashH3128_bit FingerprintAlgorithmId = 17
// Imphash. Import hash (imphash) based on the import table of a Portable Executable (PE) file producing a 128-bit (16-byte) hash value.
const Fingerprint_Algorithm_Imphash FingerprintAlgorithmId = 18
// NPF. Network Protocol Fingerprint (NPF) used to identify network protocols and applications.
const Fingerprint_Algorithm_NPF FingerprintAlgorithmId = 19
// HASSH. HASSH is a network fingerprinting standard which can be used to identify specific SSH client and server implementations.
const Fingerprint_Algorithm_HASSH FingerprintAlgorithmId = 20
// BLAKE2b_256. BLAKE2b-256 is a cryptographic hash function that produces a 256-bit (32-byte) hash value.
const Fingerprint_Algorithm_BLAKE2b_256 FingerprintAlgorithmId = 21
// BLAKE2b_384. BLAKE2b-384 is a cryptographic hash function that produces a 384-bit (48-byte) hash value.
const Fingerprint_Algorithm_BLAKE2b_384 FingerprintAlgorithmId = 22
// BLAKE2b_512. BLAKE2b-512 is a cryptographic hash function that produces a 512-bit (64-byte) hash value.
const Fingerprint_Algorithm_BLAKE2b_512 FingerprintAlgorithmId = 23
// BLAKE3. BLAKE3 is a cryptographic hash function that produces a 256-bit (32-byte) hash value.
const Fingerprint_Algorithm_BLAKE3 FingerprintAlgorithmId = 24
// ADLER_32. ADLER-32 is a checksum algorithm that produces a 32-bit hash value typically used to detect data corruption.
const Fingerprint_Algorithm_ADLER_32 FingerprintAlgorithmId = 25
// MD2. MD2 is a cryptographic hash function that produces a 128-bit (16-byte) hash value.
const Fingerprint_Algorithm_MD2 FingerprintAlgorithmId = 26
// MD4. MD4 is a cryptographic hash function that produces a 128-bit (16-byte) hash value.
const Fingerprint_Algorithm_MD4 FingerprintAlgorithmId = 27
// MD6. MD6 hash producing a variable-length hash value.
const Fingerprint_Algorithm_MD6 FingerprintAlgorithmId = 28
// Other. The algorithm is not mapped. See the <code>algorithm</code> attribute, which contains a data source specific value.
const Fingerprint_Algorithm_Other FingerprintAlgorithmId = 99

// FirewallObjectTypeId Values
// Type ID. The normalized kind of object.

// Unknown. The kind of object is unknown.
const FirewallObject_Type_Unknown FirewallObjectTypeId = 0
// Host. A single address.
const FirewallObject_Type_Host FirewallObjectTypeId = 1
// Network. An address block, as CIDR.
const FirewallObject_Type_Network FirewallObjectTypeId = 2
// AddressRange. A run of addresses from a first to a last.
const FirewallObject_Type_AddressRange FirewallObjectTypeId = 3
// FQDN. A domain name.
const FirewallObject_Type_FQDN FirewallObjectTypeId = 4
// AddressGroup. A group of addresses, possibly nested.
const FirewallObject_Type_AddressGroup FirewallObjectTypeId = 5
// Service. A protocol, with the ports it covers.
const FirewallObject_Type_Service FirewallObjectTypeId = 6
// ServiceGroup. A group of services, possibly nested.
const FirewallObject_Type_ServiceGroup FirewallObjectTypeId = 7
// Other. The kind of object is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const FirewallObject_Type_Other FirewallObjectTypeId = 99

// FirewallRuleActionId Values
// Action ID. The normalized action the rule applies to matching traffic.

// Unknown. The action was unknown.
const FirewallRule_Action_Unknown FirewallRuleActionId = 0
// Allowed. The activity was allowed.
const FirewallRule_Action_Allowed FirewallRuleActionId = 1
// Denied. The attempted activity was denied.
const FirewallRule_Action_Denied FirewallRuleActionId = 2
// Other. The action was not mapped. See the <code>action</code> attribute, which contains a data source specific value.
const FirewallRule_Action_Other FirewallRuleActionId = 99

// FirewallRuleDirectionId Values
// Direction ID. The normalized direction of the traffic the rule applies to.

// Unknown. The connection direction is unknown.
const FirewallRule_Direction_Unknown FirewallRuleDirectionId = 0
// Inbound. Inbound network connection. The connection originated from the Internet or outside network, destined for services on the inside network.
const FirewallRule_Direction_Inbound FirewallRuleDirectionId = 1
// Outbound. Outbound network connection. The connection originated from inside the network, destined for services on the Internet or outside network.
const FirewallRule_Direction_Outbound FirewallRuleDirectionId = 2
// Lateral. Lateral network connection. The connection originated from inside the network, destined for services on the inside network.
const FirewallRule_Direction_Lateral FirewallRuleDirectionId = 3
// Local. Local network connection (<code>localhost</code>). The connection is intra-device, originating from and destined for services running on the same device.
const FirewallRule_Direction_Local FirewallRuleDirectionId = 4
// Other. The direction is not mapped. See the <code>direction</code> attribute, which contains a data source specific value.
const FirewallRule_Direction_Other FirewallRuleDirectionId = 99

// GpuInfoBusTypeId Values
// Bus Type ID. The normalized identifier of the attachment bus or interface standard.

// Unknown. The bus type is unknown or not reported.
const GpuInfo_BusType_Unknown GpuInfoBusTypeId = 0
// Onboard. The device is attached directly on the motherboard or SoC (often referred to as 'integrated' or 'onboard').
const GpuInfo_BusType_Onboard GpuInfoBusTypeId = 1
// PCIex16. Peripheral Component Interconnect Express slot with 16 lanes, typically used for high‑bandwidth add‑in devices.
const GpuInfo_BusType_PCIex16 GpuInfoBusTypeId = 2
// PCIex8. Peripheral Component Interconnect Express slot with 8 lanes; common for high‑performance NICs, storage controllers, and accelerators.
const GpuInfo_BusType_PCIex8 GpuInfoBusTypeId = 3
// MXMTypeA. Mobile PCI Express Module (MXM) Type A form factor (compact laptop/embedded GPU module).
const GpuInfo_BusType_MXMTypeA GpuInfoBusTypeId = 4
// MXMTypeB. Mobile PCI Express Module (MXM) Type B form factor (larger laptop/embedded GPU module).
const GpuInfo_BusType_MXMTypeB GpuInfoBusTypeId = 5
// M_2. M.2 (NGFF) internal module form factor/connector exposing PCIe (and/or SATA/USB) for SSDs and add‑in modules.
const GpuInfo_BusType_M_2 GpuInfoBusTypeId = 6
// CXL. Compute Express Link (CXL), an open cache‑coherent interconnect for processors, memory expansion, and accelerators built on the PCIe physical layer.
const GpuInfo_BusType_CXL GpuInfoBusTypeId = 7
// Other. A bus or interface standard not covered by the defined values; the exact value is reported by the event source.
const GpuInfo_BusType_Other GpuInfoBusTypeId = 99

// GpuInfoVramModeId Values
// VRAM Mode ID. The normalized identifier of the video memory attachment mode.

// Unknown. The VRAM mode is unknown or not reported.
const GpuInfo_VramMode_Unknown GpuInfoVramModeId = 0
// Shared. Video memory is allocated from system memory.
const GpuInfo_VramMode_Shared GpuInfoVramModeId = 1
// Dedicated. Video memory is physically separate from system memory.
const GpuInfo_VramMode_Dedicated GpuInfoVramModeId = 2
// Other. A VRAM mode not covered by the defined values; the exact value is reported by the event source.
const GpuInfo_VramMode_Other GpuInfoVramModeId = 99

// GraphQueryLanguageId Values
// Query Language ID. The normalized identifier of a graph query language that can be used to interact with the graph.

// Unknown. The Query Language is unknown.
const Graph_QueryLanguage_Unknown GraphQueryLanguageId = 0
// Cypher. A declarative graph query language developed by Neo4j that allows for expressive and efficient querying of graph databases.
const Graph_QueryLanguage_Cypher GraphQueryLanguageId = 1
// GraphQL. A query language for APIs that enables declarative data fetching and provides a complete description of the data in the API.
const Graph_QueryLanguage_GraphQL GraphQueryLanguageId = 2
// Gremlin. A graph traversal language and virtual machine developed by Apache TinkerPop that enables graph computing across different graph databases.
const Graph_QueryLanguage_Gremlin GraphQueryLanguageId = 3
// GQL. An ISO standard graph query language designed to provide a unified way to query graph databases.
const Graph_QueryLanguage_GQL GraphQueryLanguageId = 4
// G_CORE. A graph query language that combines features from existing languages while adding support for paths as first-class citizens.
const Graph_QueryLanguage_G_CORE GraphQueryLanguageId = 5
// PGQL. Property Graph Query Language developed by Oracle that provides SQL-like syntax for querying property graphs.
const Graph_QueryLanguage_PGQL GraphQueryLanguageId = 6
// SPARQL. A semantic query language for databases that enables querying and manipulating data stored in RDF format.
const Graph_QueryLanguage_SPARQL GraphQueryLanguageId = 7
// Other. The Query Language is not mapped. See the <code>query_language</code> attribute, which contains a data source specific value.
const Graph_QueryLanguage_Other GraphQueryLanguageId = 99

// HttpRequestHttpMethod Values
// HTTP Method. The <a target='_blank' href='https://developer.mozilla.org/en-US/docs/Web/HTTP/Methods'>HTTP request method</a> indicates the desired action to be performed for a given resource.

// Connect. The CONNECT method establishes a tunnel to the server identified by the target resource.
const HttpRequest_HttpMethod_Connect HttpRequestHttpMethod = "CONNECT"
// Delete. The DELETE method deletes the specified resource.
const HttpRequest_HttpMethod_Delete HttpRequestHttpMethod = "DELETE"
// Get. The GET method requests a representation of the specified resource. Requests using GET should only retrieve data.
const HttpRequest_HttpMethod_Get HttpRequestHttpMethod = "GET"
// Head. The HEAD method asks for a response identical to a GET request, but without the response body.
const HttpRequest_HttpMethod_Head HttpRequestHttpMethod = "HEAD"
// Options. The OPTIONS method describes the communication options for the target resource.
const HttpRequest_HttpMethod_Options HttpRequestHttpMethod = "OPTIONS"
// Patch. The PATCH method applies partial modifications to a resource.
const HttpRequest_HttpMethod_Patch HttpRequestHttpMethod = "PATCH"
// Post. The POST method submits an entity to the specified resource, often causing a change in state or side effects on the server.
const HttpRequest_HttpMethod_Post HttpRequestHttpMethod = "POST"
// Put. The PUT method replaces all current representations of the target resource with the request payload.
const HttpRequest_HttpMethod_Put HttpRequestHttpMethod = "PUT"
// Trace. The TRACE method performs a message loop-back test along the path to the target resource.
const HttpRequest_HttpMethod_Trace HttpRequestHttpMethod = "TRACE"

// IdpStateId Values
// State ID. The normalized state ID of the Identity Provider to reflect its configuration or activation status.

// Unknown. The configuration state of the Identity Provider is unknown.
const Idp_State_Unknown IdpStateId = 0
// Active. The Identity Provider is in an Active state, or otherwise enabled.
const Idp_State_Active IdpStateId = 1
// Suspended. The Identity Provider is in a Suspended state.
const Idp_State_Suspended IdpStateId = 2
// Deprecated. The Identity Provider is in a Deprecated state, or is otherwise disabled.
const Idp_State_Deprecated IdpStateId = 3
// Deleted. The Identity Provider is in a Deleted state.
const Idp_State_Deleted IdpStateId = 4
// Other. The configuration state of the Identity Provider is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const Idp_State_Other IdpStateId = 99

// Ja4FingerprintTypeId Values
// Type ID. The identifier of the JA4+ fingerprint type.

// Unknown. The type is unknown.
const Ja4Fingerprint_Type_Unknown Ja4FingerprintTypeId = 0
// JA4. TLS Client Fingerprint.
const Ja4Fingerprint_Type_JA4 Ja4FingerprintTypeId = 1
// JA4Server. TLS Server Response/Session Fingerprint.
const Ja4Fingerprint_Type_JA4Server Ja4FingerprintTypeId = 2
// JA4HTTP. HTTP Client Fingerprint.
const Ja4Fingerprint_Type_JA4HTTP Ja4FingerprintTypeId = 3
// JA4Latency. Latency Measurement/Light Distance Fingerprint.
const Ja4Fingerprint_Type_JA4Latency Ja4FingerprintTypeId = 4
// JA4X509. X509 TLS Certificate Fingerprint.
const Ja4Fingerprint_Type_JA4X509 Ja4FingerprintTypeId = 5
// JA4SSH. SSH Traffic Fingerprint.
const Ja4Fingerprint_Type_JA4SSH Ja4FingerprintTypeId = 6
// JA4TCP. Passive TCP Client Fingerprint.
const Ja4Fingerprint_Type_JA4TCP Ja4FingerprintTypeId = 7
// JA4TCPServer. Passive TCP Server Fingerprint.
const Ja4Fingerprint_Type_JA4TCPServer Ja4FingerprintTypeId = 8
// JA4TCPScan. Active TCP Server Fingerprint.
const Ja4Fingerprint_Type_JA4TCPScan Ja4FingerprintTypeId = 9
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Ja4Fingerprint_Type_Other Ja4FingerprintTypeId = 99

// JobRunStateId Values
// Run State ID. The run state ID of the job.

// Unknown. The run state is unknown.
const Job_RunState_Unknown JobRunStateId = 0
// Ready
const Job_RunState_Ready JobRunStateId = 1
// Queued
const Job_RunState_Queued JobRunStateId = 2
// Running
const Job_RunState_Running JobRunStateId = 3
// Stopped
const Job_RunState_Stopped JobRunStateId = 4
// Other. The run state is not mapped. See the <code>run_state</code> attribute, which contains a data source specific value.
const Job_RunState_Other JobRunStateId = 99

// KbArticleInstallStateId Values
// Install State ID. The normalized install state ID of the kb article.

// Unknown. The normalized install state is unknown.
const KbArticle_InstallState_Unknown KbArticleInstallStateId = 0
// Installed. The item is installed.
const KbArticle_InstallState_Installed KbArticleInstallStateId = 1
// NotInstalled. The item is not installed.
const KbArticle_InstallState_NotInstalled KbArticleInstallStateId = 2
// InstalledPendingReboot. The item is installed pending reboot operation.
const KbArticle_InstallState_InstalledPendingReboot KbArticleInstallStateId = 3
// Other. The install state is not mapped. See the <code>install_state</code> attribute, which contains a data source specific value.
const KbArticle_InstallState_Other KbArticleInstallStateId = 99

// KernelTypeId Values
// Type ID. The type of the kernel resource.

// Unknown. The type is unknown.
const Kernel_Type_Unknown KernelTypeId = 0
// SharedMutex
const Kernel_Type_SharedMutex KernelTypeId = 1
// SystemCall
const Kernel_Type_SystemCall KernelTypeId = 2
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Kernel_Type_Other KernelTypeId = 99

// KillChainPhasePhaseId Values
// Kill Chain Phase ID. The cyber kill chain phase identifier.

// Unknown. The kill chain phase is unknown.
const KillChainPhase_Phase_Unknown KillChainPhasePhaseId = 0
// Reconnaissance. The attackers pick a target and perform a detailed analysis, start collecting information (email addresses, conferences information, etc.) and evaluate the victim’s vulnerabilities to determine how to exploit them.
const KillChainPhase_Phase_Reconnaissance KillChainPhasePhaseId = 1
// Weaponization. The attackers develop a malware weapon and aim to exploit the discovered vulnerabilities.
const KillChainPhase_Phase_Weaponization KillChainPhasePhaseId = 2
// Delivery. The intruders will use various tactics, such as phishing, infected USB drives, etc.
const KillChainPhase_Phase_Delivery KillChainPhasePhaseId = 3
// Exploitation. The intruders start leveraging vulnerabilities to executed code on the victim’s system.
const KillChainPhase_Phase_Exploitation KillChainPhasePhaseId = 4
// Installation. The intruders install malware on the victim’s system.
const KillChainPhase_Phase_Installation KillChainPhasePhaseId = 5
// Command_Control. Malware opens a command channel to enable the intruders to remotely manipulate the victim's system.
const KillChainPhase_Phase_Command_Control KillChainPhasePhaseId = 6
// ActionsonObjectives. With hands-on keyboard access, intruders accomplish the mission’s goal.
const KillChainPhase_Phase_ActionsonObjectives KillChainPhasePhaseId = 7
// Other. The kill chain phase is not mapped. See the <code>phase</code> attribute, which contains a data source specific value.
const KillChainPhase_Phase_Other KillChainPhasePhaseId = 99

// MalwareScanInfoTypeId Values
// Type ID. The type id of the scan.

// Unknown. The type is unknown.
const MalwareScanInfo_Type_Unknown MalwareScanInfoTypeId = 0
// Manual. The scan was manually initiated by the user or administrator.
const MalwareScanInfo_Type_Manual MalwareScanInfoTypeId = 1
// Scheduled. The scan was started based on scheduler.
const MalwareScanInfo_Type_Scheduled MalwareScanInfoTypeId = 2
// UpdatedContent. The scan was triggered by a content update.
const MalwareScanInfo_Type_UpdatedContent MalwareScanInfoTypeId = 3
// QuarantinedItems. The scan was triggered by newly quarantined items.
const MalwareScanInfo_Type_QuarantinedItems MalwareScanInfoTypeId = 4
// AttachedMedia. The scan was triggered by the attachment of removable media.
const MalwareScanInfo_Type_AttachedMedia MalwareScanInfoTypeId = 5
// UserLogon. The scan was started due to a user logon.
const MalwareScanInfo_Type_UserLogon MalwareScanInfoTypeId = 6
// ELAM. The scan was triggered by an Early Launch Anti-Malware (ELAM) detection.
const MalwareScanInfo_Type_ELAM MalwareScanInfoTypeId = 7
// Other. The scan type id is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const MalwareScanInfo_Type_Other MalwareScanInfoTypeId = 99

// MalwareClassificationIds Values
// Classification IDs. The list of normalized identifiers of the malware classifications.

// Unknown. The classification is unknown.
const Malware_ClassificationIds_Unknown MalwareClassificationIds = 0
// Adware
const Malware_ClassificationIds_Adware MalwareClassificationIds = 1
// Backdoor
const Malware_ClassificationIds_Backdoor MalwareClassificationIds = 2
// Bot
const Malware_ClassificationIds_Bot MalwareClassificationIds = 3
// Bootkit
const Malware_ClassificationIds_Bootkit MalwareClassificationIds = 4
// DDOS
const Malware_ClassificationIds_DDOS MalwareClassificationIds = 5
// Downloader
const Malware_ClassificationIds_Downloader MalwareClassificationIds = 6
// Dropper
const Malware_ClassificationIds_Dropper MalwareClassificationIds = 7
// Exploit_Kit
const Malware_ClassificationIds_Exploit_Kit MalwareClassificationIds = 8
// Keylogger
const Malware_ClassificationIds_Keylogger MalwareClassificationIds = 9
// Ransomware
const Malware_ClassificationIds_Ransomware MalwareClassificationIds = 10
// Remote_Access_Trojan
const Malware_ClassificationIds_Remote_Access_Trojan MalwareClassificationIds = 11
// Resource_Exploitation
const Malware_ClassificationIds_Resource_Exploitation MalwareClassificationIds = 13
// Rogue_Security_Software
const Malware_ClassificationIds_Rogue_Security_Software MalwareClassificationIds = 14
// Rootkit
const Malware_ClassificationIds_Rootkit MalwareClassificationIds = 15
// Screen_Capture
const Malware_ClassificationIds_Screen_Capture MalwareClassificationIds = 16
// Spyware
const Malware_ClassificationIds_Spyware MalwareClassificationIds = 17
// Trojan
const Malware_ClassificationIds_Trojan MalwareClassificationIds = 18
// Virus
const Malware_ClassificationIds_Virus MalwareClassificationIds = 19
// Webshell
const Malware_ClassificationIds_Webshell MalwareClassificationIds = 20
// Wiper
const Malware_ClassificationIds_Wiper MalwareClassificationIds = 21
// Worm
const Malware_ClassificationIds_Worm MalwareClassificationIds = 22
// Other. The classification is not mapped. See the <code>classifications</code> attribute, which contains a data source specific value.
const Malware_ClassificationIds_Other MalwareClassificationIds = 99

// MalwareSeverityId Values
// Severity ID. The normalized identifier of the malware severity.

// Unknown. The event/finding severity is unknown.
const Malware_Severity_Unknown MalwareSeverityId = 0
// Informational. Informational message. No action required.
const Malware_Severity_Informational MalwareSeverityId = 1
// Low. The user decides if action is needed.
const Malware_Severity_Low MalwareSeverityId = 2
// Medium. Action is required but the situation is not serious at this time.
const Malware_Severity_Medium MalwareSeverityId = 3
// High. Action is required immediately.
const Malware_Severity_High MalwareSeverityId = 4
// Critical. Action is required immediately and the scope is broad.
const Malware_Severity_Critical MalwareSeverityId = 5
// Fatal. An error occurred but it is too late to take remedial action.
const Malware_Severity_Fatal MalwareSeverityId = 6
// Other. The event/finding severity is not mapped. See the <code>severity</code> attribute, which contains a data source specific value.
const Malware_Severity_Other MalwareSeverityId = 99

// ManagedEntityTypeId Values
// Type ID. The type of the Managed Entity. It is recommended to also populate the <code>type</code> attribute with the associated label, or the source specific name if <code>Other</code>.

// Unknown. The type is unknown.
const ManagedEntity_Type_Unknown ManagedEntityTypeId = 0
// Device. A managed Device entity.  This item corresponds to population of the <code>device</code> attribute.
const ManagedEntity_Type_Device ManagedEntityTypeId = 1
// User. A managed User entity.  This item corresponds to population of the <code>user</code> attribute.
const ManagedEntity_Type_User ManagedEntityTypeId = 2
// Group. A managed Group entity.  This item corresponds to population of the <code>group</code> attribute.
const ManagedEntity_Type_Group ManagedEntityTypeId = 3
// Organization. A managed Organization entity.  This item corresponds to population of the <code>org</code> attribute.
const ManagedEntity_Type_Organization ManagedEntityTypeId = 4
// Policy. A managed Policy entity.  This item corresponds to population of the <code>policy</code> attribute.
const ManagedEntity_Type_Policy ManagedEntityTypeId = 5
// Email. A managed Email entity.  This item corresponds to population of the <code>email</code> attribute.
const ManagedEntity_Type_Email ManagedEntityTypeId = 6
// NetworkZone. A managed Network Zone entity. Populate the <code>name</code> attribute with the zone name and/or the <code>uid</code> attribute with the zone ID. Additional zone information can be added to the <code>data</code> attribute.
const ManagedEntity_Type_NetworkZone ManagedEntityTypeId = 7
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const ManagedEntity_Type_Other ManagedEntityTypeId = 99

// MessageContextAiRoleId Values
// AI Role ID. Specifies the functional role of the AI within the context of this message, such as retrieving information, assisting reasoning, executing a tool, or generating content.

// Unknown. Unknown role type.
const MessageContext_AiRole_Unknown MessageContextAiRoleId = 0
// User. The human user initiating a request.
const MessageContext_AiRole_User MessageContextAiRoleId = 1
// Assistant. The AI model generating a response.
const MessageContext_AiRole_Assistant MessageContextAiRoleId = 2
// Tool. A callable tool or API invoked by the assistant.
const MessageContext_AiRole_Tool MessageContextAiRoleId = 3
// Agent. A software agent that performs tasks with autonomy or delegated intent.
const MessageContext_AiRole_Agent MessageContextAiRoleId = 4
// Orchestrator. The component coordinating multiple agents or tools.
const MessageContext_AiRole_Orchestrator MessageContextAiRoleId = 5
// Retriever. A component that retrieves information or context from a knowledge source (e.g., vector DB, search system, or API).
const MessageContext_AiRole_Retriever MessageContextAiRoleId = 6
// Other. Other role type not covered above.
const MessageContext_AiRole_Other MessageContextAiRoleId = 99

// ModuleLoadTypeId Values
// Load Type ID. The normalized identifier for how the module was loaded in memory.

// Unknown. The load type is unknown.
const Module_LoadType_Unknown ModuleLoadTypeId = 0
// Standard. A normal module loaded by the normal windows loading mechanism i.e. LoadLibrary.
const Module_LoadType_Standard ModuleLoadTypeId = 1
// NonStandard. A module loaded in a way avoidant of normal windows procedures. i.e. Bootstrapped Loading/Manual Dll Loading.
const Module_LoadType_NonStandard ModuleLoadTypeId = 2
// ShellCode. A raw module in process memory that is READWRITE_EXECUTE and had a thread started in its range.
const Module_LoadType_ShellCode ModuleLoadTypeId = 3
// Mapped. A memory mapped file, typically created with CreatefileMapping/MapViewOfFile.
const Module_LoadType_Mapped ModuleLoadTypeId = 4
// NonStandardBacked. A module loaded in a non standard way. However, GetModuleFileName succeeds on this allocation.
const Module_LoadType_NonStandardBacked ModuleLoadTypeId = 5
// Other. The load type is not mapped. See the <code>load_type</code> attribute, which contains a data source specific value.
const Module_LoadType_Other ModuleLoadTypeId = 99

// NetworkConnectionInfoBoundaryId Values
// Boundary ID. <p>The normalized identifier of the boundary of the connection. </p><p> For cloud connections, this translates to the traffic-boundary (same VPC, through IGW, etc.). For traditional networks, this is described as Local, Internal, or External.</p>

// Unknown. The connection boundary is unknown.
const NetworkConnectionInfo_Boundary_Unknown NetworkConnectionInfoBoundaryId = 0
// Localhost. Local network traffic on the same endpoint.
const NetworkConnectionInfo_Boundary_Localhost NetworkConnectionInfoBoundaryId = 1
// Internal. Internal network traffic between two endpoints inside network.
const NetworkConnectionInfo_Boundary_Internal NetworkConnectionInfoBoundaryId = 2
// External. External network traffic between two endpoints on the Internet or outside the network.
const NetworkConnectionInfo_Boundary_External NetworkConnectionInfoBoundaryId = 3
// SameVPC. Through another resource in the same VPC
const NetworkConnectionInfo_Boundary_SameVPC NetworkConnectionInfoBoundaryId = 4
// Internet_VPCGateway. Through an Internet gateway or a gateway VPC endpoint
const NetworkConnectionInfo_Boundary_Internet_VPCGateway NetworkConnectionInfoBoundaryId = 5
// VirtualPrivateGateway. Through a virtual private gateway
const NetworkConnectionInfo_Boundary_VirtualPrivateGateway NetworkConnectionInfoBoundaryId = 6
// Intra_regionVPC. Through an intra-region VPC peering connection
const NetworkConnectionInfo_Boundary_Intra_regionVPC NetworkConnectionInfoBoundaryId = 7
// Inter_regionVPC. Through an inter-region VPC peering connection
const NetworkConnectionInfo_Boundary_Inter_regionVPC NetworkConnectionInfoBoundaryId = 8
// LocalGateway. Through a local gateway
const NetworkConnectionInfo_Boundary_LocalGateway NetworkConnectionInfoBoundaryId = 9
// GatewayVPC. Through a gateway VPC endpoint (Nitro-based instances only)
const NetworkConnectionInfo_Boundary_GatewayVPC NetworkConnectionInfoBoundaryId = 10
// InternetGateway. Through an Internet gateway (Nitro-based instances only)
const NetworkConnectionInfo_Boundary_InternetGateway NetworkConnectionInfoBoundaryId = 11
// Other. The boundary is not mapped. See the <code>boundary</code> attribute, which contains a data source specific value.
const NetworkConnectionInfo_Boundary_Other NetworkConnectionInfoBoundaryId = 99

// NetworkConnectionInfoDirectionId Values
// Direction ID. The normalized identifier of the direction of the initiated connection, traffic, or email.

// Unknown. The connection direction is unknown.
const NetworkConnectionInfo_Direction_Unknown NetworkConnectionInfoDirectionId = 0
// Inbound. Inbound network connection. The connection originated from the Internet or outside network, destined for services on the inside network.
const NetworkConnectionInfo_Direction_Inbound NetworkConnectionInfoDirectionId = 1
// Outbound. Outbound network connection. The connection originated from inside the network, destined for services on the Internet or outside network.
const NetworkConnectionInfo_Direction_Outbound NetworkConnectionInfoDirectionId = 2
// Lateral. Lateral network connection. The connection originated from inside the network, destined for services on the inside network.
const NetworkConnectionInfo_Direction_Lateral NetworkConnectionInfoDirectionId = 3
// Local. Local network connection (<code>localhost</code>). The connection is intra-device, originating from and destined for services running on the same device.
const NetworkConnectionInfo_Direction_Local NetworkConnectionInfoDirectionId = 4
// Other. The direction is not mapped. See the <code>direction</code> attribute, which contains a data source specific value.
const NetworkConnectionInfo_Direction_Other NetworkConnectionInfoDirectionId = 99

// NetworkConnectionInfoProtocolVerId Values
// IP Version ID. The Internet Protocol version identifier.

// Unknown. The protocol version is unknown.
const NetworkConnectionInfo_ProtocolVer_Unknown NetworkConnectionInfoProtocolVerId = 0
// InternetProtocolversion4_IPv4_
const NetworkConnectionInfo_ProtocolVer_InternetProtocolversion4_IPv4_ NetworkConnectionInfoProtocolVerId = 4
// InternetProtocolversion6_IPv6_
const NetworkConnectionInfo_ProtocolVer_InternetProtocolversion6_IPv6_ NetworkConnectionInfoProtocolVerId = 6
// Other. The protocol version is not mapped. See the <code>protocol_ver</code> attribute, which contains a data source specific value.
const NetworkConnectionInfo_ProtocolVer_Other NetworkConnectionInfoProtocolVerId = 99

// NetworkEndpointNetworkScopeId Values
// Network Scope ID. The normalized identifier of the endpoint’s network scope. The normalized network scope identifier indicates whether the endpoint resides inside the customer’s network, outside on the Internet, or if its location relative to the customer’s network cannot be determined.

// Unknown. Unknown whether this endpoint resides within the customer’s network.
const NetworkEndpoint_NetworkScope_Unknown NetworkEndpointNetworkScopeId = 0
// Internal. The endpoint resides inside the customer’s network.
const NetworkEndpoint_NetworkScope_Internal NetworkEndpointNetworkScopeId = 1
// External. The endpoint is on the Internet or otherwise external to the customer’s network.
const NetworkEndpoint_NetworkScope_External NetworkEndpointNetworkScopeId = 2
// Other. The network scope is not mapped. See the <code>network_scope</code> attribute, which contains a data source specific value.
const NetworkEndpoint_NetworkScope_Other NetworkEndpointNetworkScopeId = 99

// NetworkEndpointTypeId Values
// Type ID. The network endpoint type ID.

// Unknown. The type is unknown.
const NetworkEndpoint_Type_Unknown NetworkEndpointTypeId = 0
// Server. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Server/'>server</a>.
const NetworkEndpoint_Type_Server NetworkEndpointTypeId = 1
// Desktop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:DesktopComputer/'>desktop computer</a>.
const NetworkEndpoint_Type_Desktop NetworkEndpointTypeId = 2
// Laptop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:LaptopComputer/'>laptop computer</a>.
const NetworkEndpoint_Type_Laptop NetworkEndpointTypeId = 3
// Tablet. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:TabletComputer/'>tablet computer</a>.
const NetworkEndpoint_Type_Tablet NetworkEndpointTypeId = 4
// Mobile. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:MobilePhone/'>mobile phone</a>.
const NetworkEndpoint_Type_Mobile NetworkEndpointTypeId = 5
// Virtual. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:VirtualizationSoftware/'>virtual machine</a>.
const NetworkEndpoint_Type_Virtual NetworkEndpointTypeId = 6
// IOT. An <a target='_blank' href='https://www.techtarget.com/iotagenda/definition/IoT-device'>IOT (Internet of Things) device</a>.
const NetworkEndpoint_Type_IOT NetworkEndpointTypeId = 7
// Browser. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Browser/'>web browser</a>.
const NetworkEndpoint_Type_Browser NetworkEndpointTypeId = 8
// Firewall. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Firewall/'>networking firewall</a>.
const NetworkEndpoint_Type_Firewall NetworkEndpointTypeId = 9
// Switch. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Switch/'>networking switch</a>.
const NetworkEndpoint_Type_Switch NetworkEndpointTypeId = 10
// Hub. A <a target='_blank' href='https://en.wikipedia.org/wiki/Ethernet_hub'>networking hub</a>.
const NetworkEndpoint_Type_Hub NetworkEndpointTypeId = 11
// Router. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Router/'>networking router</a>.
const NetworkEndpoint_Type_Router NetworkEndpointTypeId = 12
// IDS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionDetectionSystem/'>intrusion detection system</a>.
const NetworkEndpoint_Type_IDS NetworkEndpointTypeId = 13
// IPS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionPreventionSystem/'>intrusion prevention system</a>.
const NetworkEndpoint_Type_IPS NetworkEndpointTypeId = 14
// LoadBalancer. A <a target='_blank' href='https://en.wikipedia.org/wiki/Load_balancing_(computing)'>Load Balancer device.</a>
const NetworkEndpoint_Type_LoadBalancer NetworkEndpointTypeId = 15
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const NetworkEndpoint_Type_Other NetworkEndpointTypeId = 99

// NetworkInterfaceTypeId Values
// Type ID. The network interface type identifier.

// Unknown. The type is unknown.
const NetworkInterface_Type_Unknown NetworkInterfaceTypeId = 0
// Wired
const NetworkInterface_Type_Wired NetworkInterfaceTypeId = 1
// Wireless
const NetworkInterface_Type_Wireless NetworkInterfaceTypeId = 2
// Mobile
const NetworkInterface_Type_Mobile NetworkInterfaceTypeId = 3
// Tunnel
const NetworkInterface_Type_Tunnel NetworkInterfaceTypeId = 4
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const NetworkInterface_Type_Other NetworkInterfaceTypeId = 99

// NetworkProxyNetworkScopeId Values
// Network Scope ID. The normalized identifier of the endpoint’s network scope. The normalized network scope identifier indicates whether the endpoint resides inside the customer’s network, outside on the Internet, or if its location relative to the customer’s network cannot be determined.

// Unknown. Unknown whether this endpoint resides within the customer’s network.
const NetworkProxy_NetworkScope_Unknown NetworkProxyNetworkScopeId = 0
// Internal. The endpoint resides inside the customer’s network.
const NetworkProxy_NetworkScope_Internal NetworkProxyNetworkScopeId = 1
// External. The endpoint is on the Internet or otherwise external to the customer’s network.
const NetworkProxy_NetworkScope_External NetworkProxyNetworkScopeId = 2
// Other. The network scope is not mapped. See the <code>network_scope</code> attribute, which contains a data source specific value.
const NetworkProxy_NetworkScope_Other NetworkProxyNetworkScopeId = 99

// NetworkProxyTypeId Values
// Type ID. The network endpoint type ID.

// Unknown. The type is unknown.
const NetworkProxy_Type_Unknown NetworkProxyTypeId = 0
// Server. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Server/'>server</a>.
const NetworkProxy_Type_Server NetworkProxyTypeId = 1
// Desktop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:DesktopComputer/'>desktop computer</a>.
const NetworkProxy_Type_Desktop NetworkProxyTypeId = 2
// Laptop. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:LaptopComputer/'>laptop computer</a>.
const NetworkProxy_Type_Laptop NetworkProxyTypeId = 3
// Tablet. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:TabletComputer/'>tablet computer</a>.
const NetworkProxy_Type_Tablet NetworkProxyTypeId = 4
// Mobile. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:MobilePhone/'>mobile phone</a>.
const NetworkProxy_Type_Mobile NetworkProxyTypeId = 5
// Virtual. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:VirtualizationSoftware/'>virtual machine</a>.
const NetworkProxy_Type_Virtual NetworkProxyTypeId = 6
// IOT. An <a target='_blank' href='https://www.techtarget.com/iotagenda/definition/IoT-device'>IOT (Internet of Things) device</a>.
const NetworkProxy_Type_IOT NetworkProxyTypeId = 7
// Browser. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Browser/'>web browser</a>.
const NetworkProxy_Type_Browser NetworkProxyTypeId = 8
// Firewall. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Firewall/'>networking firewall</a>.
const NetworkProxy_Type_Firewall NetworkProxyTypeId = 9
// Switch. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Switch/'>networking switch</a>.
const NetworkProxy_Type_Switch NetworkProxyTypeId = 10
// Hub. A <a target='_blank' href='https://en.wikipedia.org/wiki/Ethernet_hub'>networking hub</a>.
const NetworkProxy_Type_Hub NetworkProxyTypeId = 11
// Router. A <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:Router/'>networking router</a>.
const NetworkProxy_Type_Router NetworkProxyTypeId = 12
// IDS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionDetectionSystem/'>intrusion detection system</a>.
const NetworkProxy_Type_IDS NetworkProxyTypeId = 13
// IPS. An <a target='_blank' href='https://d3fend.mitre.org/dao/artifact/d3f:IntrusionPreventionSystem/'>intrusion prevention system</a>.
const NetworkProxy_Type_IPS NetworkProxyTypeId = 14
// LoadBalancer. A <a target='_blank' href='https://en.wikipedia.org/wiki/Load_balancing_(computing)'>Load Balancer device.</a>
const NetworkProxy_Type_LoadBalancer NetworkProxyTypeId = 15
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const NetworkProxy_Type_Other NetworkProxyTypeId = 99

// ObservableTypeId Values
// Type ID. The observable value type identifier.

// Unknown. Unknown observable data type.
const Observable_Type_Unknown ObservableTypeId = 0
// Hostname. Unique name assigned to a device connected to a computer network. It may be a fully qualified domain name (FQDN). For example:<br><code>r2-d2.example.com.</code>,<br><code>mx.example.com</code>
const Observable_Type_Hostname ObservableTypeId = 1
// IPAddress. Internet Protocol address (IP address), in either IPv4 or IPv6 format. For example:<br><code>192.168.200.24</code>, <br> <code>2001:0db8:85a3:0000:0000:8a2e:0370:7334</code>.
const Observable_Type_IPAddress ObservableTypeId = 2
// MACAddress. Media Access Control (MAC) address. For example:<br><code>18:36:F3:98:4F:9A</code>.
const Observable_Type_MACAddress ObservableTypeId = 3
// UserName. User name. For example:<br><code>john_doe</code>.
const Observable_Type_UserName ObservableTypeId = 4
// EmailAddress. Email address. For example:<br><code>john_doe@example.com</code>.
const Observable_Type_EmailAddress ObservableTypeId = 5
// URLString. Uniform Resource Locator (URL) string. For example:<br><code>http://www.example.com/download/trouble.exe</code>.
const Observable_Type_URLString ObservableTypeId = 6
// FileName. File name. For example:<br><code>text-file.txt</code>.
const Observable_Type_FileName ObservableTypeId = 7
// Hash. Fingerprint. A value, in any format, that maps an arbitrarily large data item to a much shorter string that uniquely identifies the original data. Examples include cryptographic hashing of a file, code signing, and Network Protocol Fingerprinting (NPF).<p><b>Note about name.</b> The type name <code>file_hast_t</code> and the caption &quot;Hash&quot; are used for legacy reasons. This type has been generalized from a file hash to a general fingerprint. The existing type name and caption were retained for backwards compatibility.
const Observable_Type_Hash ObservableTypeId = 8
// ProcessName. Process name. For example:<br><code>Notepad</code>.
const Observable_Type_ProcessName ObservableTypeId = 9
// ResourceUID. Resource unique identifier. For example, S3 Bucket name or EC2 Instance ID.
const Observable_Type_ResourceUID ObservableTypeId = 10
// Port. The TCP/UDP port number. For example:<br><code>80</code>,<br><code>22</code>.
const Observable_Type_Port ObservableTypeId = 11
// Subnet. The subnet represented in a CIDR notation, using the format network_address/prefix_length. The network_address can be in either IPv4 or IPv6 format. The prefix length indicates the number of bits used for the network portion, and the remaining bits are available for host addresses within that subnet. For example:<br><code>192.168.1.0/24</code>,<br><code>2001:0db8:85a3:0000::/64</code>
const Observable_Type_Subnet ObservableTypeId = 12
// Endpoint. The Endpoint object describes a physical or virtual device that connects to and exchanges information with a computer network. Some examples of endpoints are mobile devices, desktop computers, virtual machines, embedded devices, and servers. Internet-of-Things devices—like cameras, lighting, refrigerators, security systems, smart speakers, and thermostats—are also endpoints.
const Observable_Type_Endpoint ObservableTypeId = 20
// User. The User object describes the characteristics of a user/person or a security principal.
const Observable_Type_User ObservableTypeId = 21
// Email. The Email object describes the email metadata such as sender, recipients, and direction, and can include embedded URLs and files.
const Observable_Type_Email ObservableTypeId = 22
// UniformResourceLocator. The Uniform Resource Locator (URL) object describes the characteristics of a URL.
const Observable_Type_UniformResourceLocator ObservableTypeId = 23
// File. The File object represents the metadata associated with a file stored in a computer system. It encompasses information about the file itself, including its attributes, properties, and organizational details.
const Observable_Type_File ObservableTypeId = 24
// Process. The Process object describes a running instance of a launched program.
const Observable_Type_Process ObservableTypeId = 25
// GeoLocation. The Geo Location object describes a geographical location, usually associated with an IP address.
const Observable_Type_GeoLocation ObservableTypeId = 26
// Container. The Container object describes an instance of a specific container. A container is a prepackaged, portable system image that runs isolated on an existing system using a container runtime like containerd.
const Observable_Type_Container ObservableTypeId = 27
// Fingerprint. The Fingerprint object provides detailed information about a fingerprint, which is a compact representation of data used to identify a longer piece of information, such as a public key, file content, or application implementation. It contains the algorithm or scheme and value of the fingerprint, enabling efficient and reliable identification of the associated data.
const Observable_Type_Fingerprint ObservableTypeId = 30
// FilePath. The full path to the file. For example: For example:<br><code>c:\windows\system32\svchost.exe</code>.
const Observable_Type_FilePath ObservableTypeId = 45
// Other. The observable data type is not mapped. See the <code>type</code> attribute, which may contain data source specific value.
const Observable_Type_Other ObservableTypeId = 99

// OsTypeId Values
// Type ID. The type identifier of the operating system.

// Unknown. The type is unknown.
const Os_Type_Unknown OsTypeId = 0
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Os_Type_Other OsTypeId = 99
// Windows
const Os_Type_Windows OsTypeId = 100
// WindowsMobile
const Os_Type_WindowsMobile OsTypeId = 101
// Linux
const Os_Type_Linux OsTypeId = 200
// Android
const Os_Type_Android OsTypeId = 201
// macOS
const Os_Type_macOS OsTypeId = 300
// iOS
const Os_Type_iOS OsTypeId = 301
// iPadOS
const Os_Type_iPadOS OsTypeId = 302
// Solaris
const Os_Type_Solaris OsTypeId = 400
// AIX
const Os_Type_AIX OsTypeId = 401
// HP_UX
const Os_Type_HP_UX OsTypeId = 402

// OsintConfidenceId Values
// Confidence ID. The normalized confidence refers to the accuracy of collected information related to the OSINT or how pertinent an indicator or analysis is to a specific event or finding. A low confidence means that the information collected or analysis conducted lacked detail or is not accurate enough to qualify an indicator as fully malicious.

// Unknown. The normalized confidence is unknown.
const Osint_Confidence_Unknown OsintConfidenceId = 0
// Low
const Osint_Confidence_Low OsintConfidenceId = 1
// Medium
const Osint_Confidence_Medium OsintConfidenceId = 2
// High
const Osint_Confidence_High OsintConfidenceId = 3
// Other. The confidence is not mapped to the defined enum values. See the <code>confidence</code> attribute, which contains a data source specific value.
const Osint_Confidence_Other OsintConfidenceId = 99

// OsintDetectionPatternTypeId Values
// Detection Pattern Type ID. Specifies the type of detection pattern used to identify the associated threat indicator.

// Unknown. The type is not mapped.
const Osint_DetectionPatternType_Unknown OsintDetectionPatternTypeId = 0
// STIX
const Osint_DetectionPatternType_STIX OsintDetectionPatternTypeId = 1
// PCRE
const Osint_DetectionPatternType_PCRE OsintDetectionPatternTypeId = 2
// SIGMA
const Osint_DetectionPatternType_SIGMA OsintDetectionPatternTypeId = 3
// Snort
const Osint_DetectionPatternType_Snort OsintDetectionPatternTypeId = 4
// Suricata
const Osint_DetectionPatternType_Suricata OsintDetectionPatternTypeId = 5
// YARA
const Osint_DetectionPatternType_YARA OsintDetectionPatternTypeId = 6
// Other. The detection pattern type is not mapped. See the <code>detection_pattern_type</code> attribute, which contains a data source specific value.
const Osint_DetectionPatternType_Other OsintDetectionPatternTypeId = 99

// OsintSeverityId Values
// Severity ID. The normalized severity level of the threat indicator, typically reflecting its potential impact or damage.

// Unknown. The event/finding severity is unknown.
const Osint_Severity_Unknown OsintSeverityId = 0
// Informational. Informational message. No action required.
const Osint_Severity_Informational OsintSeverityId = 1
// Low. The user decides if action is needed.
const Osint_Severity_Low OsintSeverityId = 2
// Medium. Action is required but the situation is not serious at this time.
const Osint_Severity_Medium OsintSeverityId = 3
// High. Action is required immediately.
const Osint_Severity_High OsintSeverityId = 4
// Critical. Action is required immediately and the scope is broad.
const Osint_Severity_Critical OsintSeverityId = 5
// Fatal. An error occurred but it is too late to take remedial action.
const Osint_Severity_Fatal OsintSeverityId = 6
// Other. The event/finding severity is not mapped. See the <code>severity</code> attribute, which contains a data source specific value.
const Osint_Severity_Other OsintSeverityId = 99

// OsintTlp Values
// Traffic Light Protocol. The <a target='_blank' href='https://www.first.org/tlp/'>Traffic Light Protocol</a> was created to facilitate greater sharing of potentially sensitive information and more effective collaboration. TLP provides a simple and intuitive schema for indicating with whom potentially sensitive information can be shared.

// TLP_AMBER. TLP:AMBER is for limited disclosure, recipients can only spread this on a need-to-know basis within their organization and its clients. Note that TLP:AMBER+STRICT restricts sharing to the organization only. Sources may use TLP:AMBER when information requires support to be effectively acted upon, yet carries risk to privacy, reputation, or operations if shared outside of the organizations involved. Recipients may share TLP:AMBER information with members of their own organization and its clients, but only on a need-to-know basis to protect their organization and its clients and prevent further harm. Note: if the source wants to restrict sharing to the organization only, they must specify TLP:AMBER+STRICT.
const Osint_Tlp_TLP_AMBER OsintTlp = "AMBER"
// TLP_AMBER_STRICT. TLP:AMBER is for limited disclosure, recipients can only spread this on a need-to-know basis within their organization and its clients. Note that TLP:AMBER+STRICT restricts sharing to the organization only. Sources may use TLP:AMBER when information requires support to be effectively acted upon, yet carries risk to privacy, reputation, or operations if shared outside of the organizations involved. Recipients may share TLP:AMBER information with members of their own organization and its clients, but only on a need-to-know basis to protect their organization and its clients and prevent further harm. Note: if the source wants to restrict sharing to the organization only, they must specify TLP:AMBER+STRICT.
const Osint_Tlp_TLP_AMBER_STRICT OsintTlp = "AMBER STRICT"
// TLP_CLEAR. TLP:CLEAR denotes that recipients can spread this to the world, there is no limit on disclosure. Sources may use TLP:CLEAR when information carries minimal or no foreseeable risk of misuse, in accordance with applicable rules and procedures for public release. Subject to standard copyright rules, TLP:CLEAR information may be shared without restriction.
const Osint_Tlp_TLP_CLEAR OsintTlp = "CLEAR"
// TLP_GREEN. TLP:GREEN is for limited disclosure, recipients can spread this within their community. Sources may use TLP:GREEN when information is useful to increase awareness within their wider community. Recipients may share TLP:GREEN information with peers and partner organizations within their community, but not via publicly accessible channels. TLP:GREEN information may not be shared outside of the community. Note: when “community” is not defined, assume the cybersecurity/defense community.
const Osint_Tlp_TLP_GREEN OsintTlp = "GREEN"
// TLP_RED. TLP:RED is for the eyes and ears of individual recipients only, no further disclosure. Sources may use TLP:RED when information cannot be effectively acted upon without significant risk for the privacy, reputation, or operations of the organizations involved. Recipients may therefore not share TLP:RED information with anyone else. In the context of a meeting, for example, TLP:RED information is limited to those present at the meeting.
const Osint_Tlp_TLP_RED OsintTlp = "RED"
// TLP_WHITE. TLP:WHITE and TLP:CLEAR may be used interchangeably, TLP:WHITE is the most up to date (as of TLP 2.0) usage.
const Osint_Tlp_TLP_WHITE OsintTlp = "WHITE"

// OsintTypeId Values
// Indicator Type ID. The OSINT indicator type ID.

// Unknown. The indicator type is ambiguous or there is not a related indicator for the OSINT object.
const Osint_Type_Unknown OsintTypeId = 0
// IPAddress. An IPv4 or IPv6 address.
const Osint_Type_IPAddress OsintTypeId = 1
// Domain. A full-qualified domain name (FQDN), subdomain, or partial domain.
const Osint_Type_Domain OsintTypeId = 2
// Hostname. A hostname or computer name.
const Osint_Type_Hostname OsintTypeId = 3
// Hash. Any type of hash e.g., MD5, SHA1, SHA2, BLAKE, BLAKE2, SSDEEP, VHASH, etc. generated from a file, malware sample, request header, or otherwise used to identify a pertinent artifact.
const Osint_Type_Hash OsintTypeId = 4
// URL. A Uniform Resource Locator (URL) or Uniform Resource Indicator (URI).
const Osint_Type_URL OsintTypeId = 5
// UserAgent. A User Agent typically seen in HTTP request headers.
const Osint_Type_UserAgent OsintTypeId = 6
// DigitalCertificate. The serial number, fingerprint, or full content of an X.509 digital certificate.
const Osint_Type_DigitalCertificate OsintTypeId = 7
// Email. The contents of an email or any related information to an email object.
const Osint_Type_Email OsintTypeId = 8
// EmailAddress. An email address.
const Osint_Type_EmailAddress OsintTypeId = 9
// Vulnerability. A CVE ID, CWE ID, or other identifier for a weakness, exploit, bug, or misconfiguration.
const Osint_Type_Vulnerability OsintTypeId = 10
// File. A file or metadata about a file.
const Osint_Type_File OsintTypeId = 11
// RegistryKey. A Windows Registry Key.
const Osint_Type_RegistryKey OsintTypeId = 12
// RegistryValue. A Windows Registry Value.
const Osint_Type_RegistryValue OsintTypeId = 13
// CommandLine. A partial or full Command Line used to invoke scripts or other remote commands.
const Osint_Type_CommandLine OsintTypeId = 14
// Other. The indicator type is not directly listed.
const Osint_Type_Other OsintTypeId = 99

// PackageTypeId Values
// Type ID. The type of software package.

// Unknown. The type is unknown.
const Package_Type_Unknown PackageTypeId = 0
// Application. An application software package.
const Package_Type_Application PackageTypeId = 1
// OperatingSystem. An operating system software package.
const Package_Type_OperatingSystem PackageTypeId = 2
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Package_Type_Other PackageTypeId = 99

// PacketEncodingId Values
// Encoding ID. The normalized identifier of the encoding method used to represent the packet data as a string.

// Unknown. The encoding format of the packet data is not known.
const Packet_Encoding_Unknown PacketEncodingId = 0
// Base64. The packet data is encoded using Base64.
const Packet_Encoding_Base64 PacketEncodingId = 1
// Hexadecimal. The packet data is encoded as a hexadecimal string representation of the raw bytes.
const Packet_Encoding_Hexadecimal PacketEncodingId = 2
// URLEncoded. The packet data is encoded using percent-encoding (URL encoding).
const Packet_Encoding_URLEncoded PacketEncodingId = 3
// Other. The encoding method is not mapped. Refer to the <code>encoding</code> field for the original source-specific value.
const Packet_Encoding_Other PacketEncodingId = 99

// PacketFormatId Values
// Format ID. The normalized identifier of the packet capture format.

// Unknown. The packet format is unknown.
const Packet_Format_Unknown PacketFormatId = 0
// PCAP. Standard libpcap/tcpdump packet capture file format.
const Packet_Format_PCAP PacketFormatId = 1
// PCAPNG. Next-generation PCAP format that supports multiple interfaces and enhanced metadata.
const Packet_Format_PCAPNG PacketFormatId = 2
// Snoop. Solaris/Unix capture format.
const Packet_Format_Snoop PacketFormatId = 3
// ERF. Extensible Record Format used by Endace network monitoring hardware.
const Packet_Format_ERF PacketFormatId = 4
// NetMon. Microsoft Network Monitor capture file format.
const Packet_Format_NetMon PacketFormatId = 5
// 5Views. Accellent 5Views packet capture format.
const Packet_Format_5Views PacketFormatId = 6
// Other. The packet format is not mapped. Refer to the <code>format</code> field for the original source-specific value.
const Packet_Format_Other PacketFormatId = 99

// PacketSourceId Values
// Source ID. A normalized numeric identifier that specifies how the packet was obtained or generated.

// Unknown. The packet source is unknown.
const Packet_Source_Unknown PacketSourceId = 0
// Wire. The packet was captured directly from a network interface.
const Packet_Source_Wire PacketSourceId = 1
// Stream. The packet was reconstructed or derived from a stream of packets.
const Packet_Source_Stream PacketSourceId = 2
// Decoder. The packet was generated or extracted by a protocol decoder or analysis engine.
const Packet_Source_Decoder PacketSourceId = 3
// TAP. The packet was captured from a physical network Test Access Point (TAP) device used for passive monitoring.
const Packet_Source_TAP PacketSourceId = 4
// SPAN. The packet was captured from a switch Switched Port Analyzer (SPAN) or mirror port.
const Packet_Source_SPAN PacketSourceId = 5
// Endpoint. The packet was captured by a host-based agent or endpoint detection and response (EDR) sensor.
const Packet_Source_Endpoint PacketSourceId = 6
// Virtual. The packet was captured from a virtual network interface, virtual switch, or container network.
const Packet_Source_Virtual PacketSourceId = 7
// Other. The packet source is not mapped. Refer to the <code>source</code> field for the original source-specific value.
const Packet_Source_Other PacketSourceId = 99

// PeripheralDeviceTypeId Values
// Peripheral Device Type ID. The normalized peripheral device type ID.

// Unknown. The peripheral device type is unknown.
const PeripheralDevice_Type_Unknown PeripheralDeviceTypeId = 0
// ExternalStorage. The peripheral device is an external storage device.
const PeripheralDevice_Type_ExternalStorage PeripheralDeviceTypeId = 1
// Keyboard. The peripheral device is a keyboard.
const PeripheralDevice_Type_Keyboard PeripheralDeviceTypeId = 2
// Mouse. The peripheral device is a mouse.
const PeripheralDevice_Type_Mouse PeripheralDeviceTypeId = 3
// Printer. The peripheral device is a printer.
const PeripheralDevice_Type_Printer PeripheralDeviceTypeId = 4
// Monitor. The peripheral device is a monitor.
const PeripheralDevice_Type_Monitor PeripheralDeviceTypeId = 5
// Microphone. The peripheral device is a microphone.
const PeripheralDevice_Type_Microphone PeripheralDeviceTypeId = 6
// Webcam. The peripheral device is a webcam.
const PeripheralDevice_Type_Webcam PeripheralDeviceTypeId = 7
// Other. The peripheral device type is not mapped. See the <code>type</code> attribute which contains an event source specific value.
const PeripheralDevice_Type_Other PeripheralDeviceTypeId = 99

// PhishingProgramStateId Values
// State ID. The normalized state of the phishing program.

// Unknown. The state is unknown.
const PhishingProgram_State_Unknown PhishingProgramStateId = 0
// Other. The state is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const PhishingProgram_State_Other PhishingProgramStateId = 99

// PhishingSimulationStateId Values
// State ID. The normalized state of the phishing simulation run.

// Unknown. The state is unknown.
const PhishingSimulation_State_Unknown PhishingSimulationStateId = 0
// Draft. The phishing simulation is a draft.
const PhishingSimulation_State_Draft PhishingSimulationStateId = 1
// Scheduled. The phishing simulation is scheduled to be sent.
const PhishingSimulation_State_Scheduled PhishingSimulationStateId = 2
// Running. The phishing simulation is running.
const PhishingSimulation_State_Running PhishingSimulationStateId = 3
// Completed. The phishing simulation is completed.
const PhishingSimulation_State_Completed PhishingSimulationStateId = 4
// Canceled. The phishing simulation is canceled.
const PhishingSimulation_State_Canceled PhishingSimulationStateId = 5
// Failed. The phishing simulation is failed.
const PhishingSimulation_State_Failed PhishingSimulationStateId = 6
// Other. The state is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const PhishingSimulation_State_Other PhishingSimulationStateId = 99

// PhishingSimulationTypeId Values
// Type ID. The normalized type of the phishing simulation.

// Unknown. The type is unknown.
const PhishingSimulation_Type_Unknown PhishingSimulationTypeId = 0
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const PhishingSimulation_Type_Other PhishingSimulationTypeId = 99

// PolicyModeId Values
// Mode ID. The normalized indication of whether the policy blocks what it matches or only reports it. Absent when the policy has no such mode.

// Unknown. The mode is unknown.
const Policy_Mode_Unknown PolicyModeId = 0
// Detect. Matches are reported but not blocked.
const Policy_Mode_Detect PolicyModeId = 1
// Prevent. Matches are blocked.
const Policy_Mode_Prevent PolicyModeId = 2
// Other. The mode is not mapped. See the <code>mode</code> attribute, which contains a data source specific value.
const Policy_Mode_Other PolicyModeId = 99

// PrincipalTypeId Values
// Type ID. The normalized identifier of the principal type.

// Unknown. The principal type is unknown.
const Principal_Type_Unknown PrincipalTypeId = 0
// User. A user, including a service account the data source models as a user. See <code>user.type_id</code>.
const Principal_Type_User PrincipalTypeId = 1
// Group. A group.
const Principal_Type_Group PrincipalTypeId = 2
// Application. An application. For example, a service principal or managed identity.
const Principal_Type_Application PrincipalTypeId = 3
// AllUsers. Every user in the organization or tenant. Not public or anonymous access.
const Principal_Type_AllUsers PrincipalTypeId = 4
// Other. The principal type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Principal_Type_Other PrincipalTypeId = 99

// PrivilegeInfoTypeId Values
// Type ID. The normalized type of the privilege.

// Unknown. The privilege type is unknown.
const PrivilegeInfo_Type_Unknown PrivilegeInfoTypeId = 0
// Read. A read-type privilege that permits viewing or retrieving data. Examples: <code>s3:GetObject</code>, <code>Microsoft.Storage/storageAccounts/read</code>, <code>storage.objects.get</code>.
const PrivilegeInfo_Type_Read PrivilegeInfoTypeId = 1
// Write. A write-type privilege that permits creating, modifying, or deleting data. Examples: <code>s3:PutObject</code>, <code>Microsoft.Storage/storageAccounts/write</code>, <code>storage.objects.create</code>.
const PrivilegeInfo_Type_Write PrivilegeInfoTypeId = 2
// Execute. An execute-type privilege that permits running operations or invoking functions. Examples: <code>lambda:InvokeFunction</code>, <code>Microsoft.Compute/virtualMachines/start/action</code>.
const PrivilegeInfo_Type_Execute PrivilegeInfoTypeId = 3
// Other. The privilege type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const PrivilegeInfo_Type_Other PrivilegeInfoTypeId = 99

// ProcessIntegrityId Values
// Integrity Level. The normalized identifier of the process integrity level (Windows only).

// Unknown. The integrity level is unknown.
const Process_Integrity_Unknown ProcessIntegrityId = 0
// Untrusted
const Process_Integrity_Untrusted ProcessIntegrityId = 1
// Low
const Process_Integrity_Low ProcessIntegrityId = 2
// Medium
const Process_Integrity_Medium ProcessIntegrityId = 3
// High
const Process_Integrity_High ProcessIntegrityId = 4
// System
const Process_Integrity_System ProcessIntegrityId = 5
// Protected
const Process_Integrity_Protected ProcessIntegrityId = 6
// Other. The integrity level is not mapped. See the <code>integrity</code> attribute, which contains a data source specific value.
const Process_Integrity_Other ProcessIntegrityId = 99

// ProgrammaticCredentialTypeId Values
// Type ID. The normalized identifier of the programmatic credential type.

// Unknown. The credential type is unknown.
const ProgrammaticCredential_Type_Unknown ProgrammaticCredentialTypeId = 0
// APIKey. An API key.
const ProgrammaticCredential_Type_APIKey ProgrammaticCredentialTypeId = 1
// ClientSecret. A client secret or password registered for an application.
const ProgrammaticCredential_Type_ClientSecret ProgrammaticCredentialTypeId = 2
// Certificate. A certificate or public key registered for the credential holder. For example, a client authentication certificate or a token-signing certificate.
const ProgrammaticCredential_Type_Certificate ProgrammaticCredentialTypeId = 3
// AccessToken. An access token issued through an OAuth or similar authorization flow.
const ProgrammaticCredential_Type_AccessToken ProgrammaticCredentialTypeId = 4
// ServiceAccountKey. A key issued for a service account.
const ProgrammaticCredential_Type_ServiceAccountKey ProgrammaticCredentialTypeId = 5
// PersonalAccessToken. A token a user issues for themselves to access an API.
const ProgrammaticCredential_Type_PersonalAccessToken ProgrammaticCredentialTypeId = 6
// Other. The credential type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const ProgrammaticCredential_Type_Other ProgrammaticCredentialTypeId = 99

// QueryEvidenceQueryTypeId Values
// Query Type ID. The normalized type of system query performed against a device or system component.

// Unknown. The query type was unknown or not specified.
const QueryEvidence_QueryType_Unknown QueryEvidenceQueryTypeId = 0
// Kernel. A query about kernel resources including system calls, shared mutex, or other kernel components.
const QueryEvidence_QueryType_Kernel QueryEvidenceQueryTypeId = 1
// File. A query about file attributes, metadata, content, hash values, or properties.
const QueryEvidence_QueryType_File QueryEvidenceQueryTypeId = 2
// Folder. A query about folder attributes, metadata, content, or structure.
const QueryEvidence_QueryType_Folder QueryEvidenceQueryTypeId = 3
// AdminGroup. A query about group membership, privileges, domain, or group properties.
const QueryEvidence_QueryType_AdminGroup QueryEvidenceQueryTypeId = 4
// Job. A query about scheduled jobs, their command lines, run states, or execution times.
const QueryEvidence_QueryType_Job QueryEvidenceQueryTypeId = 5
// Module. A query about loaded modules, their base addresses, load types, or function entry points.
const QueryEvidence_QueryType_Module QueryEvidenceQueryTypeId = 6
// NetworkConnection. A query about active network connections, boundaries, protocols, or TCP states.
const QueryEvidence_QueryType_NetworkConnection QueryEvidenceQueryTypeId = 7
// NetworkInterfaces. A query about physical or virtual network interfaces, their IP/MAC addresses, or types.
const QueryEvidence_QueryType_NetworkInterfaces QueryEvidenceQueryTypeId = 8
// PeripheralDevice. A query about attached peripheral devices, their classes, models, or vendor information.
const QueryEvidence_QueryType_PeripheralDevice QueryEvidenceQueryTypeId = 9
// Process. A query about running processes, command lines, ancestry, loaded modules, or execution context.
const QueryEvidence_QueryType_Process QueryEvidenceQueryTypeId = 10
// Service. A query about system services, their names, versions, labels, or properties.
const QueryEvidence_QueryType_Service QueryEvidenceQueryTypeId = 11
// Session. A query about authenticated user or service sessions, their creation times, or issuer details.
const QueryEvidence_QueryType_Session QueryEvidenceQueryTypeId = 12
// User. A query about user accounts, their properties, credentials, or domain information.
const QueryEvidence_QueryType_User QueryEvidenceQueryTypeId = 13
// Users. A query about multiple users belonging to an administrative group.
const QueryEvidence_QueryType_Users QueryEvidenceQueryTypeId = 14
// StartupItem. A query about startup configuration items, their run modes, start types, or current states.
const QueryEvidence_QueryType_StartupItem QueryEvidenceQueryTypeId = 15
// RegistryKey. A Windows-specific query about registry keys, their paths, security descriptors, or modification times.
const QueryEvidence_QueryType_RegistryKey QueryEvidenceQueryTypeId = 16
// RegistryValue. A Windows-specific query about registry values, their data types, content, or names.
const QueryEvidence_QueryType_RegistryValue QueryEvidenceQueryTypeId = 17
// Prefetch. A Windows-specific query about prefetch files, their run counts, last execution times, or existence.
const QueryEvidence_QueryType_Prefetch QueryEvidenceQueryTypeId = 18
// Other. The query type was not mapped to a standard category. See the query_type attribute for source-specific value.
const QueryEvidence_QueryType_Other QueryEvidenceQueryTypeId = 99

// QueryEvidenceTcpStateId Values
// TCP State ID. The state of the TCP socket for the network connection.

// Unknown. The socket state is unknown.
const QueryEvidence_TcpState_Unknown QueryEvidenceTcpStateId = 0
// ESTABLISHED. The socket has an established connection between a local application and a remote peer.
const QueryEvidence_TcpState_ESTABLISHED QueryEvidenceTcpStateId = 1
// SYN_SENT. The socket is actively trying to establish a connection to a remote peer.
const QueryEvidence_TcpState_SYN_SENT QueryEvidenceTcpStateId = 2
// SYN_RECEIVED. The socket has passively received a connection request from a remote peer.
const QueryEvidence_TcpState_SYN_RECEIVED QueryEvidenceTcpStateId = 3
// FIN_WAIT_1. The socket connection has been closed by the local application, the remote peer has not yet acknowledged the close, and the system is waiting for it to close its half of the connection.
const QueryEvidence_TcpState_FIN_WAIT_1 QueryEvidenceTcpStateId = 4
// FIN_WAIT_2. The socket connection has been closed by the local application, the remote peer has acknowledged the close, and the system is waiting for it to close its half of the connection.
const QueryEvidence_TcpState_FIN_WAIT_2 QueryEvidenceTcpStateId = 5
// TIME_WAIT. The socket connection has been closed by the local application, the remote peer has closed its half of the connection, and the system is waiting to be sure that the remote peer received the last acknowledgement.
const QueryEvidence_TcpState_TIME_WAIT QueryEvidenceTcpStateId = 6
// CLOSED. The socket is not in use.
const QueryEvidence_TcpState_CLOSED QueryEvidenceTcpStateId = 7
// CLOSE_WAIT. The socket connection has been closed by the remote peer, and the system is waiting for the local application to close its half of the connection.
const QueryEvidence_TcpState_CLOSE_WAIT QueryEvidenceTcpStateId = 8
// LAST_ACK. The socket connection has been closed by the remote peer, the local application has closed its half of the connection, and the system is waiting for the remote peer to acknowledge the close.
const QueryEvidence_TcpState_LAST_ACK QueryEvidenceTcpStateId = 9
// LISTEN. The socket is listening for incoming connections.
const QueryEvidence_TcpState_LISTEN QueryEvidenceTcpStateId = 10
// CLOSING. The socket connection has been closed by the local application and the remote peer simultaneously, and the remote peer has not yet acknowledged the close attempt of the local application.
const QueryEvidence_TcpState_CLOSING QueryEvidenceTcpStateId = 11

// RelatedEventSeverityId Values
// Severity ID. <p>The normalized identifier of the event/finding severity.</p>The normalized severity is a measurement the effort and expense required to manage and resolve an event or incident. Smaller numerical values represent lower impact events, and larger numerical values represent higher impact events.

// Unknown. The event/finding severity is unknown.
const RelatedEvent_Severity_Unknown RelatedEventSeverityId = 0
// Informational. Informational message. No action required.
const RelatedEvent_Severity_Informational RelatedEventSeverityId = 1
// Low. The user decides if action is needed.
const RelatedEvent_Severity_Low RelatedEventSeverityId = 2
// Medium. Action is required but the situation is not serious at this time.
const RelatedEvent_Severity_Medium RelatedEventSeverityId = 3
// High. Action is required immediately.
const RelatedEvent_Severity_High RelatedEventSeverityId = 4
// Critical. Action is required immediately and the scope is broad.
const RelatedEvent_Severity_Critical RelatedEventSeverityId = 5
// Fatal. An error occurred but it is too late to take remedial action.
const RelatedEvent_Severity_Fatal RelatedEventSeverityId = 6
// Other. The event/finding severity is not mapped. See the <code>severity</code> attribute, which contains a data source specific value.
const RelatedEvent_Severity_Other RelatedEventSeverityId = 99

// ReputationScoreId Values
// Reputation Score ID. The normalized reputation score identifier.

// Unknown. The reputation score is unknown.
const Reputation_Score_Unknown ReputationScoreId = 0
// VerySafe. Long history of good behavior.
const Reputation_Score_VerySafe ReputationScoreId = 1
// Safe. Consistently good behavior.
const Reputation_Score_Safe ReputationScoreId = 2
// ProbablySafe. Reasonable history of good behavior.
const Reputation_Score_ProbablySafe ReputationScoreId = 3
// LeansSafe. Starting to establish a history of normal behavior.
const Reputation_Score_LeansSafe ReputationScoreId = 4
// MaynotbeSafe. No established history of normal behavior.
const Reputation_Score_MaynotbeSafe ReputationScoreId = 5
// ExerciseCaution. Starting to establish a history of suspicious or risky behavior.
const Reputation_Score_ExerciseCaution ReputationScoreId = 6
// Suspicious_Risky. A site with a history of suspicious or risky behavior. (spam, scam, potentially unwanted software, potentially malicious).
const Reputation_Score_Suspicious_Risky ReputationScoreId = 7
// PossiblyMalicious. Strong possibility of maliciousness.
const Reputation_Score_PossiblyMalicious ReputationScoreId = 8
// ProbablyMalicious. Indicators of maliciousness.
const Reputation_Score_ProbablyMalicious ReputationScoreId = 9
// Malicious. Proven evidence of maliciousness.
const Reputation_Score_Malicious ReputationScoreId = 10
// Other. The reputation score is not mapped. See the <code>rep_score</code> attribute, which contains a data source specific value.
const Reputation_Score_Other ReputationScoreId = 99

// ResourceDetailsRoleId Values
// Role ID. The normalized identifier of the resource's role in the context of the event or finding.

// Unknown. The role is unknown.
const ResourceDetails_Role_Unknown ResourceDetailsRoleId = 0
// Target. The resource is the primary target or subject of the event/finding.
const ResourceDetails_Role_Target ResourceDetailsRoleId = 1
// Actor. The resource is acting as the initiator or performer in the context of the event/finding.
const ResourceDetails_Role_Actor ResourceDetailsRoleId = 2
// Affected. The resource was impacted or affected by the event/finding.
const ResourceDetails_Role_Affected ResourceDetailsRoleId = 3
// Related. The resource is related to or associated with the event/finding.
const ResourceDetails_Role_Related ResourceDetailsRoleId = 4
// Other. The role is not mapped. See the role attribute, which contains a data source specific value.
const ResourceDetails_Role_Other ResourceDetailsRoleId = 99

// SbomRelationshipRelationshipId Values
// Relationship ID. The normalized identifier of the relationship between the two elements.

// Unknown. The relationship is unknown.
const SbomRelationship_Relationship_Unknown SbomRelationshipRelationshipId = 0
// DependsOn. The component is a dependency of another component. Can be used to define both direct and transitive dependencies.
const SbomRelationship_Relationship_DependsOn SbomRelationshipRelationshipId = 1
// Other. The relationship is not mapped. See the <code>relationship</code> attribute, which contains a data source specific value.
const SbomRelationship_Relationship_Other SbomRelationshipRelationshipId = 99

// SbomTypeId Values
// Type ID. The type of SBOM.

// Unknown. The type is unknown.
const Sbom_Type_Unknown SbomTypeId = 0
// SPDX. System Package Data Exchange (SPDX®) is an open standard capable of representing systems with software components in as SBOMs (Software Bill of Materials) and other AI, data and security references supporting a range of risk management use cases. The SPDX specification is a freely available international open standard (ISO/IEC 5692:2021).
const Sbom_Type_SPDX SbomTypeId = 1
// CycloneDX. CycloneDX is an International Standard for Bill of Materials (ECMA-424).
const Sbom_Type_CycloneDX SbomTypeId = 2
// SWID. The International Organization for Standardization (ISO) and the International Electrotechnical Commission (IEC) publishes, ISO/IEC 19770-2, a standard for software identification (SWID) tags that defines a structured metadata format for describing a software product. A SWID tag document is composed of a structured set of data elements that identify the software product
const Sbom_Type_SWID SbomTypeId = 3
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Sbom_Type_Other SbomTypeId = 99

// ScanTypeId Values
// Type ID. The type id of the scan.

// Unknown. The type is unknown.
const Scan_Type_Unknown ScanTypeId = 0
// Manual. The scan was manually initiated by the user or administrator.
const Scan_Type_Manual ScanTypeId = 1
// Scheduled. The scan was started based on scheduler.
const Scan_Type_Scheduled ScanTypeId = 2
// UpdatedContent. The scan was triggered by a content update.
const Scan_Type_UpdatedContent ScanTypeId = 3
// QuarantinedItems. The scan was triggered by newly quarantined items.
const Scan_Type_QuarantinedItems ScanTypeId = 4
// AttachedMedia. The scan was triggered by the attachment of removable media.
const Scan_Type_AttachedMedia ScanTypeId = 5
// UserLogon. The scan was started due to a user logon.
const Scan_Type_UserLogon ScanTypeId = 6
// ELAM. The scan was triggered by an Early Launch Anti-Malware (ELAM) detection.
const Scan_Type_ELAM ScanTypeId = 7
// Other. The scan type id is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Scan_Type_Other ScanTypeId = 99

// ScimAuthProtocolId Values
// Auth Protocol ID. The normalized identifier of the authorization protocol used by the SCIM resource.

// Unknown. The authentication protocol is unknown.
const Scim_AuthProtocol_Unknown ScimAuthProtocolId = 0
// NTLM
const Scim_AuthProtocol_NTLM ScimAuthProtocolId = 1
// Kerberos
const Scim_AuthProtocol_Kerberos ScimAuthProtocolId = 2
// Digest
const Scim_AuthProtocol_Digest ScimAuthProtocolId = 3
// OpenID
const Scim_AuthProtocol_OpenID ScimAuthProtocolId = 4
// SAML
const Scim_AuthProtocol_SAML ScimAuthProtocolId = 5
// OAUTH2_0
const Scim_AuthProtocol_OAUTH2_0 ScimAuthProtocolId = 6
// PAP
const Scim_AuthProtocol_PAP ScimAuthProtocolId = 7
// CHAP
const Scim_AuthProtocol_CHAP ScimAuthProtocolId = 8
// EAP
const Scim_AuthProtocol_EAP ScimAuthProtocolId = 9
// RADIUS
const Scim_AuthProtocol_RADIUS ScimAuthProtocolId = 10
// BasicAuthentication
const Scim_AuthProtocol_BasicAuthentication ScimAuthProtocolId = 11
// LDAP
const Scim_AuthProtocol_LDAP ScimAuthProtocolId = 12
// Other. The authentication protocol is not mapped. See the <code>auth_protocol</code> attribute, which contains a data source specific value.
const Scim_AuthProtocol_Other ScimAuthProtocolId = 99

// ScimStateId Values
// State ID. The normalized state ID of the SCIM resource to reflect its activation status.

// Unknown. The provisioning state of the SCIM resource is unknown.
const Scim_State_Unknown ScimStateId = 0
// Pending. The SCIM resource is Pending activation or creation.
const Scim_State_Pending ScimStateId = 1
// Active. The SCIM resource is in an Active state, or otherwise enabled.
const Scim_State_Active ScimStateId = 2
// Failed. The SCIM resource is in a Failed state.
const Scim_State_Failed ScimStateId = 3
// Deleted. The SCIM resource is in a Deleted state, or otherwise disabled.
const Scim_State_Deleted ScimStateId = 4
// Other. The provisioning state of the SCIM resource is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const Scim_State_Other ScimStateId = 99

// ScriptTypeId Values
// Type ID. The normalized script type ID.

// Unknown. The script type is unknown.
const Script_Type_Unknown ScriptTypeId = 0
// WindowsCommandPrompt
const Script_Type_WindowsCommandPrompt ScriptTypeId = 1
// PowerShell
const Script_Type_PowerShell ScriptTypeId = 2
// Python
const Script_Type_Python ScriptTypeId = 3
// JavaScript
const Script_Type_JavaScript ScriptTypeId = 4
// VBScript
const Script_Type_VBScript ScriptTypeId = 5
// UnixShell
const Script_Type_UnixShell ScriptTypeId = 6
// VBA
const Script_Type_VBA ScriptTypeId = 7
// Other. The script type is not mapped. See the <code>type</code> attribute which contains an event source specific value.
const Script_Type_Other ScriptTypeId = 99

// SecurityStateStateId Values
// Security State ID. The security state of the managed entity.

// Unknown. The security state is unknown.
const SecurityState_State_Unknown SecurityStateStateId = 0
// Missingoroutdatedcontent. The content is missing or outdated.
const SecurityState_State_Missingoroutdatedcontent SecurityStateStateId = 1
// Policymismatch. Not in compliance with the expected security policy.
const SecurityState_State_Policymismatch SecurityStateStateId = 2
// Innetworkquarantine. Isolated from the network.
const SecurityState_State_Innetworkquarantine SecurityStateStateId = 3
// Protectionoff. Not protected by a security solution.
const SecurityState_State_Protectionoff SecurityStateStateId = 4
// Protectionmalfunction. The security solution is not functioning properly.
const SecurityState_State_Protectionmalfunction SecurityStateStateId = 5
// Protectionnotlicensed. The security solution does not have a valid license.
const SecurityState_State_Protectionnotlicensed SecurityStateStateId = 6
// Unremediatedthreat. A detected threat has not been remediated.
const SecurityState_State_Unremediatedthreat SecurityStateStateId = 7
// Suspiciousreputation. Reputation of the entity is suspicious.
const SecurityState_State_Suspiciousreputation SecurityStateStateId = 8
// Rebootpending. A reboot is required for one or more pending actions.
const SecurityState_State_Rebootpending SecurityStateStateId = 9
// Contentislocked. The content is locked to a specific version.
const SecurityState_State_Contentislocked SecurityStateStateId = 10
// Notinstalled. The entity is not installed.
const SecurityState_State_Notinstalled SecurityStateStateId = 11
// Writablesystempartition. The system partition is writeable.
const SecurityState_State_Writablesystempartition SecurityStateStateId = 12
// SafetyNetfailure. The device has failed the SafetyNet check.
const SecurityState_State_SafetyNetfailure SecurityStateStateId = 13
// Failedbootverify. The device has failed the boot verification process.
const SecurityState_State_Failedbootverify SecurityStateStateId = 14
// Modifiedexecutionenvironment. The execution environment has been modified.
const SecurityState_State_Modifiedexecutionenvironment SecurityStateStateId = 15
// SELinuxdisabled. The SELinux security feature has been disabled.
const SecurityState_State_SELinuxdisabled SecurityStateStateId = 16
// Elevatedprivilegeshell. An elevated privilege shell has been detected.
const SecurityState_State_Elevatedprivilegeshell SecurityStateStateId = 17
// iOSfilesystemaltered. The file system has been altered on an iOS device.
const SecurityState_State_iOSfilesystemaltered SecurityStateStateId = 18
// Openremoteaccess. Remote access is enabled.
const SecurityState_State_Openremoteaccess SecurityStateStateId = 19
// OTAupdatesdisabled. Mobile OTA (Over The Air) updates have been disabled.
const SecurityState_State_OTAupdatesdisabled SecurityStateStateId = 20
// Rooted. The device has been modified to allow root access.
const SecurityState_State_Rooted SecurityStateStateId = 21
// Androidpartitionmodified. The Android partition has been modified.
const SecurityState_State_Androidpartitionmodified SecurityStateStateId = 22
// Compliancefailure. The entity is not compliant with the associated security policy.
const SecurityState_State_Compliancefailure SecurityStateStateId = 23
// Other. The security state is not mapped. See the <code>state</code> attribute, which contains data source specific values.
const SecurityState_State_Other SecurityStateStateId = 99

// SoftwareComponentRelationshipId Values
// Relationship ID. The normalized identifier of the relationship between two software components.

// Unknown. The relationship is unknown.
const SoftwareComponent_Relationship_Unknown SoftwareComponentRelationshipId = 0
// DependsOn. The component is a dependency of another component. Can be used to define both direct and transitive dependencies.
const SoftwareComponent_Relationship_DependsOn SoftwareComponentRelationshipId = 1
// Other. The relationship is not mapped. See the <code>relationship</code> attribute, which contains a data source specific value.
const SoftwareComponent_Relationship_Other SoftwareComponentRelationshipId = 99

// SoftwareComponentTypeId Values
// Type ID. The type of software component.

// Unknown. The type is unknown.
const SoftwareComponent_Type_Unknown SoftwareComponentTypeId = 0
// Framework. A software framework.
const SoftwareComponent_Type_Framework SoftwareComponentTypeId = 1
// Library. A software library.
const SoftwareComponent_Type_Library SoftwareComponentTypeId = 2
// OperatingSystem. An operating system. Useful for SBOMs of container images.
const SoftwareComponent_Type_OperatingSystem SoftwareComponentTypeId = 3
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const SoftwareComponent_Type_Other SoftwareComponentTypeId = 99

// SsoAuthProtocolId Values
// Auth Protocol ID. The normalized identifier of the authentication protocol used by the SSO resource.

// Unknown. The authentication protocol is unknown.
const Sso_AuthProtocol_Unknown SsoAuthProtocolId = 0
// NTLM
const Sso_AuthProtocol_NTLM SsoAuthProtocolId = 1
// Kerberos
const Sso_AuthProtocol_Kerberos SsoAuthProtocolId = 2
// Digest
const Sso_AuthProtocol_Digest SsoAuthProtocolId = 3
// OpenID
const Sso_AuthProtocol_OpenID SsoAuthProtocolId = 4
// SAML
const Sso_AuthProtocol_SAML SsoAuthProtocolId = 5
// OAUTH2_0
const Sso_AuthProtocol_OAUTH2_0 SsoAuthProtocolId = 6
// PAP
const Sso_AuthProtocol_PAP SsoAuthProtocolId = 7
// CHAP
const Sso_AuthProtocol_CHAP SsoAuthProtocolId = 8
// EAP
const Sso_AuthProtocol_EAP SsoAuthProtocolId = 9
// RADIUS
const Sso_AuthProtocol_RADIUS SsoAuthProtocolId = 10
// BasicAuthentication
const Sso_AuthProtocol_BasicAuthentication SsoAuthProtocolId = 11
// LDAP
const Sso_AuthProtocol_LDAP SsoAuthProtocolId = 12
// Other. The authentication protocol is not mapped. See the <code>auth_protocol</code> attribute, which contains a data source specific value.
const Sso_AuthProtocol_Other SsoAuthProtocolId = 99

// StartupItemRunModeIds Values
// Run Mode IDs. The list of normalized identifiers that describe the startup items' properties when it is running.  Use this field to capture extended information about the process, which may depend on the type of startup item.  E.g., A Windows service that interacts with the desktop.

// Unknown. The run mode is unknown.
const StartupItem_RunModeIds_Unknown StartupItemRunModeIds = 0
// Interactive. The startup item interacts with the desktop.
const StartupItem_RunModeIds_Interactive StartupItemRunModeIds = 1
// OwnProcess. The startup item runs in its own process.
const StartupItem_RunModeIds_OwnProcess StartupItemRunModeIds = 2
// SharedProcess. The startup item runs in a shared process.
const StartupItem_RunModeIds_SharedProcess StartupItemRunModeIds = 3
// Other. The run mode is not mapped. See the <code>run_modes</code> attribute, which contains data source specific values.
const StartupItem_RunModeIds_Other StartupItemRunModeIds = 99

// StartupItemRunStateId Values
// Run State ID. The run state ID of the startup item.

// Unknown. The run state is unknown.
const StartupItem_RunState_Unknown StartupItemRunStateId = 0
// Stopped. The service is not running.
const StartupItem_RunState_Stopped StartupItemRunStateId = 1
// StartPending. The service is starting.
const StartupItem_RunState_StartPending StartupItemRunStateId = 2
// StopPending. The service is stopping.
const StartupItem_RunState_StopPending StartupItemRunStateId = 3
// Running. The service is running.
const StartupItem_RunState_Running StartupItemRunStateId = 4
// ContinuePending. The service is pending continue.
const StartupItem_RunState_ContinuePending StartupItemRunStateId = 5
// PausePending. The service is pending pause.
const StartupItem_RunState_PausePending StartupItemRunStateId = 6
// Paused. The service is paused.
const StartupItem_RunState_Paused StartupItemRunStateId = 7
// RestartPending. The service is pending restart.
const StartupItem_RunState_RestartPending StartupItemRunStateId = 8
// Other. The run state is not mapped. See the <code>run_state</code> attribute, which contains a data source specific value.
const StartupItem_RunState_Other StartupItemRunStateId = 99

// StartupItemStartTypeId Values
// Start Type ID. The start type ID of the startup item.

// Unknown. The start type is unknown.
const StartupItem_StartType_Unknown StartupItemStartTypeId = 0
// Auto. Service started automatically during system startup.
const StartupItem_StartType_Auto StartupItemStartTypeId = 1
// Boot. Device driver started by the system loader.
const StartupItem_StartType_Boot StartupItemStartTypeId = 2
// OnDemand. Started on demand. For example, by the Windows Service Control Manager when a process calls the <i>StartService</i> function.
const StartupItem_StartType_OnDemand StartupItemStartTypeId = 3
// Disabled. The service is disabled, and cannot be started.
const StartupItem_StartType_Disabled StartupItemStartTypeId = 4
// AllLogins. Started on all user logins.
const StartupItem_StartType_AllLogins StartupItemStartTypeId = 5
// SpecificUserLogin. Started on specific user logins.
const StartupItem_StartType_SpecificUserLogin StartupItemStartTypeId = 6
// Scheduled. Stared according to a schedule.
const StartupItem_StartType_Scheduled StartupItemStartTypeId = 7
// SystemChanged. Started when a system item, such as a file or registry key, changes.
const StartupItem_StartType_SystemChanged StartupItemStartTypeId = 8
// Other. The start type is not mapped. See the <code>start_type</code> attribute, which contains a data source specific value.
const StartupItem_StartType_Other StartupItemStartTypeId = 99

// StartupItemTypeId Values
// Type ID. The startup item type identifier.

// Unknown. The type is unknown.
const StartupItem_Type_Unknown StartupItemTypeId = 0
// KernelModeDriver. Kernel mode driver.
const StartupItem_Type_KernelModeDriver StartupItemTypeId = 1
// UserModeDriver. User mode driver.
const StartupItem_Type_UserModeDriver StartupItemTypeId = 2
// Service. A background process typically managed by the operating system, e.g., a service process on Windows or a systemd-managed daemon on Linux.
const StartupItem_Type_Service StartupItemTypeId = 3
// UserModeApplication. An application that runs in the user space.
const StartupItem_Type_UserModeApplication StartupItemTypeId = 4
// Autoload. The macOS Autoload Application.
const StartupItem_Type_Autoload StartupItemTypeId = 5
// SystemExtension. System extensions on macOS enables 3rd parties to extend the capabilities of macOS.
const StartupItem_Type_SystemExtension StartupItemTypeId = 6
// KernelExtension. Kernel extensions on macOS includes Apple provided pre-installs and 3rd party installs which enables support for specific hardware or software features not natively supported by macOS.
const StartupItem_Type_KernelExtension StartupItemTypeId = 7
// ScheduledJob_Task. A job or task that runs on a configured schedule.
const StartupItem_Type_ScheduledJob_Task StartupItemTypeId = 8
// Other. The startup item type is not mapped. See the <code>type</code> attribute, which contains data source specific values.
const StartupItem_Type_Other StartupItemTypeId = 99

// ThreatActorTypeId Values
// Threat Actor Type ID. The normalized datastore resource type identifier.

// Unknown. The threat actor type is unknown.
const ThreatActor_Type_Unknown ThreatActorTypeId = 0
// Nation_state
const ThreatActor_Type_Nation_state ThreatActorTypeId = 1
// Cybercriminal
const ThreatActor_Type_Cybercriminal ThreatActorTypeId = 2
// Hacktivists
const ThreatActor_Type_Hacktivists ThreatActorTypeId = 3
// Insider
const ThreatActor_Type_Insider ThreatActorTypeId = 4
// Other. The threat actor type is not mapped.
const ThreatActor_Type_Other ThreatActorTypeId = 99

// TicketStatusId Values
// Ticket Status ID. The normalized identifier for the ticket status.

// Unknown. The status is unknown.
const Ticket_Status_Unknown TicketStatusId = 0
// New. The ticket is new and yet to be reviewed.
const Ticket_Status_New TicketStatusId = 1
// InProgress. The ticket is actively being worked on.
const Ticket_Status_InProgress TicketStatusId = 2
// Notified. Relevant parties have been notified about the ticket.
const Ticket_Status_Notified TicketStatusId = 3
// OnHold. Work on the ticket is temporarily suspended.
const Ticket_Status_OnHold TicketStatusId = 4
// Resolved. The ticket is resolved and a solution is implemented, pending confirmation or verification from the requestor.
const Ticket_Status_Resolved TicketStatusId = 5
// Closed. The ticket has been completed and closed.
const Ticket_Status_Closed TicketStatusId = 6
// Canceled. The ticket has been canceled and will not be processed.
const Ticket_Status_Canceled TicketStatusId = 7
// Reopened. The ticket was previously closed, but has been reopened.
const Ticket_Status_Reopened TicketStatusId = 8
// Other. The status is not mapped. See the <code>status</code> attribute, which contains a data source specific value.
const Ticket_Status_Other TicketStatusId = 99

// TicketTypeId Values
// Ticket Type ID. The normalized identifier for the ticket type.

// Unknown. The type is unknown.
const Ticket_Type_Unknown TicketTypeId = 0
// Internal
const Ticket_Type_Internal TicketTypeId = 1
// External
const Ticket_Type_External TicketTypeId = 2
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Ticket_Type_Other TicketTypeId = 99

// TimespanTypeId Values
// Time Span Type ID. The normalized identifier for the time span duration type.

// Unknown. The type is unknown.
const Timespan_Type_Unknown TimespanTypeId = 0
// Milliseconds
const Timespan_Type_Milliseconds TimespanTypeId = 1
// Seconds
const Timespan_Type_Seconds TimespanTypeId = 2
// Minutes
const Timespan_Type_Minutes TimespanTypeId = 3
// Hours
const Timespan_Type_Hours TimespanTypeId = 4
// Days
const Timespan_Type_Days TimespanTypeId = 5
// Weeks
const Timespan_Type_Weeks TimespanTypeId = 6
// Months
const Timespan_Type_Months TimespanTypeId = 7
// Years
const Timespan_Type_Years TimespanTypeId = 8
// TimeInterval. The <code>start_time</code> and <code>end_time</code> should be set.
const Timespan_Type_TimeInterval TimespanTypeId = 9
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Timespan_Type_Other TimespanTypeId = 99

// TlsExtensionTypeId Values
// Type ID. The TLS extension type identifier. See <a target='_blank' href='https://datatracker.ietf.org/doc/html/rfc8446#page-35'>The Transport Layer Security (TLS) extension page</a>.

// server_name. The Server Name Indication extension.
const TlsExtension_Type_server_name TlsExtensionTypeId = 0
// maximum_fragment_length. The Maximum Fragment Length Negotiation extension.
const TlsExtension_Type_maximum_fragment_length TlsExtensionTypeId = 1
// status_request. The Certificate Status Request extension.
const TlsExtension_Type_status_request TlsExtensionTypeId = 5
// supported_groups. The Supported Groups extension.
const TlsExtension_Type_supported_groups TlsExtensionTypeId = 10
// signature_algorithms. The Signature Algorithms extension.
const TlsExtension_Type_signature_algorithms TlsExtensionTypeId = 13
// use_srtp. The Use SRTP data protection extension.
const TlsExtension_Type_use_srtp TlsExtensionTypeId = 14
// heartbeat. The Heartbeat extension.
const TlsExtension_Type_heartbeat TlsExtensionTypeId = 15
// application_layer_protocol_negotiation. The Application-Layer Protocol Negotiation extension.
const TlsExtension_Type_application_layer_protocol_negotiation TlsExtensionTypeId = 16
// signed_certificate_timestamp. The Signed Certificate Timestamp extension.
const TlsExtension_Type_signed_certificate_timestamp TlsExtensionTypeId = 18
// client_certificate_type. The Client Certificate Type extension.
const TlsExtension_Type_client_certificate_type TlsExtensionTypeId = 19
// server_certificate_type. The Server Certificate Type extension.
const TlsExtension_Type_server_certificate_type TlsExtensionTypeId = 20
// padding. The Padding extension.
const TlsExtension_Type_padding TlsExtensionTypeId = 21
// pre_shared_key. The Pre Shared Key extension.
const TlsExtension_Type_pre_shared_key TlsExtensionTypeId = 41
// early_data. The Early Data extension.
const TlsExtension_Type_early_data TlsExtensionTypeId = 42
// supported_versions. The Supported Versions extension.
const TlsExtension_Type_supported_versions TlsExtensionTypeId = 43
// cookie. The Cookie extension.
const TlsExtension_Type_cookie TlsExtensionTypeId = 44
// psk_key_exchange_modes. The Pre-Shared Key Exchange Modes extension.
const TlsExtension_Type_psk_key_exchange_modes TlsExtensionTypeId = 45
// certificate_authorities. The Certificate Authorities extension.
const TlsExtension_Type_certificate_authorities TlsExtensionTypeId = 47
// oid_filters. The OID Filters extension.
const TlsExtension_Type_oid_filters TlsExtensionTypeId = 48
// post_handshake_auth. The Post-Handshake Client Authentication extension.
const TlsExtension_Type_post_handshake_auth TlsExtensionTypeId = 49
// signature_algorithms_cert. The Signature Algorithms extension.
const TlsExtension_Type_signature_algorithms_cert TlsExtensionTypeId = 50
// key_share. The Key Share extension.
const TlsExtension_Type_key_share TlsExtensionTypeId = 51
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const TlsExtension_Type_Other TlsExtensionTypeId = 99

// TokenTypeId Values
// Type ID. The normalized token type identifier. Valid values: 0 (Unknown), 1 (Ticket Granting Ticket - Kerberos), 2 (Service Ticket - Kerberos), 3 (Identity Token - OIDC), 4 (Refresh Token - OIDC), 5 (SAML Assertion), 6 (Client Token - IdP-issued), 7 (API Token - generic API keys), 99 (Other).

// Unknown. The token type is unknown.
const Token_Type_Unknown TokenTypeId = 0
// TicketGrantingTicket. Ticket Granting Ticket (TGT) for Kerberos.
const Token_Type_TicketGrantingTicket TokenTypeId = 1
// ServiceTicket. Service Ticket (ST) for Kerberos.
const Token_Type_ServiceTicket TokenTypeId = 2
// IdentityToken. Identity (ID) Token for OIDC.
const Token_Type_IdentityToken TokenTypeId = 3
// RefreshToken. Refresh Token for OIDC.
const Token_Type_RefreshToken TokenTypeId = 4
// SAMLAssertion. Authentication Assertion for SAML.
const Token_Type_SAMLAssertion TokenTypeId = 5
// ClientToken. Client Token issued by an Identity Provider (IdP) for application authentication. Use this value for IdP-issued tokens used for service-to-service authentication. Examples: Microsoft Entra ID Application Registration client secrets, Okta API tokens, Auth0 Machine-to-Machine tokens. Key characteristic: These tokens are issued by Identity Providers, not by individual services.
const Token_Type_ClientToken TokenTypeId = 6
// APIToken. A generic API token or API key used for authenticating API requests. Use this value for service-specific API authentication tokens that are NOT issued by Identity Providers. Examples: REST API keys, GraphQL API keys, Stripe API keys, Twilio API keys, AWS API keys. Key characteristic: These tokens are issued by individual services/platforms, not by Identity Providers.
const Token_Type_APIToken TokenTypeId = 7
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const Token_Type_Other TokenTypeId = 99

// TrainingCampaignStateId Values
// State ID. The normalized state of the training campaign.

// Unknown. The state is unknown.
const TrainingCampaign_State_Unknown TrainingCampaignStateId = 0
// Draft. The training campaign is a draft.
const TrainingCampaign_State_Draft TrainingCampaignStateId = 1
// Building. The training campaign is building.
const TrainingCampaign_State_Building TrainingCampaignStateId = 2
// Scheduled. The training campaign is scheduled to start.
const TrainingCampaign_State_Scheduled TrainingCampaignStateId = 3
// Active. The training campaign is active.
const TrainingCampaign_State_Active TrainingCampaignStateId = 4
// Completed. The training campaign is completed.
const TrainingCampaign_State_Completed TrainingCampaignStateId = 5
// Canceled. The training campaign is canceled.
const TrainingCampaign_State_Canceled TrainingCampaignStateId = 6
// Other. The state is not mapped. See the <code>state</code> attribute, which contains a data source specific value.
const TrainingCampaign_State_Other TrainingCampaignStateId = 99

// UnmannedAerialSystemTypeId Values
// Type ID. The UAS type identifier.

// Unknown_Undeclared. The UAS type is empty or not declared.
const UnmannedAerialSystem_Type_Unknown_Undeclared UnmannedAerialSystemTypeId = 0
// Airplane
const UnmannedAerialSystem_Type_Airplane UnmannedAerialSystemTypeId = 1
// Helicopter. Can also be a Multi-rotor Unmanned Aircraft (e.g., Quad-copter).
const UnmannedAerialSystem_Type_Helicopter UnmannedAerialSystemTypeId = 2
// Gyroplane
const UnmannedAerialSystem_Type_Gyroplane UnmannedAerialSystemTypeId = 3
// HybridLift. Fixed wing aircraft that can take off vertically.
const UnmannedAerialSystem_Type_HybridLift UnmannedAerialSystemTypeId = 4
// Ornithopter
const UnmannedAerialSystem_Type_Ornithopter UnmannedAerialSystemTypeId = 5
// Glider
const UnmannedAerialSystem_Type_Glider UnmannedAerialSystemTypeId = 6
// Kite
const UnmannedAerialSystem_Type_Kite UnmannedAerialSystemTypeId = 7
// FreeBalloon
const UnmannedAerialSystem_Type_FreeBalloon UnmannedAerialSystemTypeId = 8
// CaptiveBalloon
const UnmannedAerialSystem_Type_CaptiveBalloon UnmannedAerialSystemTypeId = 9
// Airship. E.g., a blimp.
const UnmannedAerialSystem_Type_Airship UnmannedAerialSystemTypeId = 10
// FreeFall_Parachute. Parachutes, or objects without any power or propulsion mechanism.
const UnmannedAerialSystem_Type_FreeFall_Parachute UnmannedAerialSystemTypeId = 11
// Rocket
const UnmannedAerialSystem_Type_Rocket UnmannedAerialSystemTypeId = 12
// TetheredPoweredAircraft
const UnmannedAerialSystem_Type_TetheredPoweredAircraft UnmannedAerialSystemTypeId = 13
// GroundObstacle
const UnmannedAerialSystem_Type_GroundObstacle UnmannedAerialSystemTypeId = 14
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const UnmannedAerialSystem_Type_Other UnmannedAerialSystemTypeId = 99

// UnmannedSystemOperatingAreaTypeId Values
// Type ID. The operating area type identifier.

// Unknown_Undeclared. The UA type is empty or not declared.
const UnmannedSystemOperatingArea_Type_Unknown_Undeclared UnmannedSystemOperatingAreaTypeId = 0
// TakeoffLocation
const UnmannedSystemOperatingArea_Type_TakeoffLocation UnmannedSystemOperatingAreaTypeId = 1
// FixedLocation
const UnmannedSystemOperatingArea_Type_FixedLocation UnmannedSystemOperatingAreaTypeId = 2
// DynamicLocation
const UnmannedSystemOperatingArea_Type_DynamicLocation UnmannedSystemOperatingAreaTypeId = 3
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const UnmannedSystemOperatingArea_Type_Other UnmannedSystemOperatingAreaTypeId = 99

// UnresolvedConditionReasonId Values
// Reason ID. The normalized reason the condition is unresolved.

// Unknown. The reason is unknown.
const UnresolvedCondition_Reason_Unknown UnresolvedConditionReasonId = 0
// FQDN. The condition names a domain, whose addresses are looked up as traffic arrives.
const UnresolvedCondition_Reason_FQDN UnresolvedConditionReasonId = 1
// Geolocation. The condition names a country, a continent or another geographic area.
const UnresolvedCondition_Reason_Geolocation UnresolvedConditionReasonId = 2
// DynamicObject. The condition names a set of addresses the source fills in at run time.
const UnresolvedCondition_Reason_DynamicObject UnresolvedConditionReasonId = 3
// WildcardMask. The condition is an address with a mask that no CIDR can express.
const UnresolvedCondition_Reason_WildcardMask UnresolvedConditionReasonId = 4
// DeviceOverride. The condition names an object whose value differs between the devices the rule applies to.
const UnresolvedCondition_Reason_DeviceOverride UnresolvedConditionReasonId = 5
// UnreadableObject. The condition names an object whose value could not be read.
const UnresolvedCondition_Reason_UnreadableObject UnresolvedConditionReasonId = 6
// SourcePort. The condition matches the port traffic comes from.
const UnresolvedCondition_Reason_SourcePort UnresolvedConditionReasonId = 7
// ICMPType. The condition matches an ICMP type or code.
const UnresolvedCondition_Reason_ICMPType UnresolvedConditionReasonId = 8
// Application. The condition matches the application traffic belongs to.
const UnresolvedCondition_Reason_Application UnresolvedConditionReasonId = 9
// URL. The condition matches a URL or a category of URLs.
const UnresolvedCondition_Reason_URL UnresolvedConditionReasonId = 10
// VLANTag. The condition matches a VLAN tag.
const UnresolvedCondition_Reason_VLANTag UnresolvedConditionReasonId = 11
// User. The condition matches a user or a group of users.
const UnresolvedCondition_Reason_User UnresolvedConditionReasonId = 12
// SecurityGroup. The condition matches a security group or a security group tag.
const UnresolvedCondition_Reason_SecurityGroup UnresolvedConditionReasonId = 13
// Zone. The condition names a network zone in a form that can't be mapped.
const UnresolvedCondition_Reason_Zone UnresolvedConditionReasonId = 14
// TimeRange. The rule applies only during a set time.
const UnresolvedCondition_Reason_TimeRange UnresolvedConditionReasonId = 15
// EmptyGroup. The condition names a group with no members.
const UnresolvedCondition_Reason_EmptyGroup UnresolvedConditionReasonId = 16
// OverrideNotChecked. The condition names an object whose value may differ between devices, and whether it does could not be checked.
const UnresolvedCondition_Reason_OverrideNotChecked UnresolvedConditionReasonId = 17
// Other. The reason is not mapped. See the <code>reason</code> attribute, which contains a data source specific value.
const UnresolvedCondition_Reason_Other UnresolvedConditionReasonId = 99

// UrlCategoryIds Values
// Website Categorization IDs. The Website categorization identifiers.

// Unknown. The Domain/URL category is unknown.
const Url_CategoryIds_Unknown UrlCategoryIds = 0
// Adult_MatureContent
const Url_CategoryIds_Adult_MatureContent UrlCategoryIds = 1
// Pornography
const Url_CategoryIds_Pornography UrlCategoryIds = 3
// SexEducation
const Url_CategoryIds_SexEducation UrlCategoryIds = 4
// IntimateApparel_Swimsuit
const Url_CategoryIds_IntimateApparel_Swimsuit UrlCategoryIds = 5
// Nudity
const Url_CategoryIds_Nudity UrlCategoryIds = 6
// Extreme
const Url_CategoryIds_Extreme UrlCategoryIds = 7
// Scam_Questionable_Illegal
const Url_CategoryIds_Scam_Questionable_Illegal UrlCategoryIds = 9
// Gambling
const Url_CategoryIds_Gambling UrlCategoryIds = 11
// Violence_Hate_Racism
const Url_CategoryIds_Violence_Hate_Racism UrlCategoryIds = 14
// Weapons
const Url_CategoryIds_Weapons UrlCategoryIds = 15
// Abortion
const Url_CategoryIds_Abortion UrlCategoryIds = 16
// Hacking
const Url_CategoryIds_Hacking UrlCategoryIds = 17
// Phishing
const Url_CategoryIds_Phishing UrlCategoryIds = 18
// Entertainment
const Url_CategoryIds_Entertainment UrlCategoryIds = 20
// Business_Economy
const Url_CategoryIds_Business_Economy UrlCategoryIds = 21
// AlternativeSpirituality_Belief
const Url_CategoryIds_AlternativeSpirituality_Belief UrlCategoryIds = 22
// Alcohol
const Url_CategoryIds_Alcohol UrlCategoryIds = 23
// Tobacco
const Url_CategoryIds_Tobacco UrlCategoryIds = 24
// ControlledSubstances
const Url_CategoryIds_ControlledSubstances UrlCategoryIds = 25
// ChildPornography
const Url_CategoryIds_ChildPornography UrlCategoryIds = 26
// Education
const Url_CategoryIds_Education UrlCategoryIds = 27
// CharitableOrganizations
const Url_CategoryIds_CharitableOrganizations UrlCategoryIds = 29
// Art_Culture
const Url_CategoryIds_Art_Culture UrlCategoryIds = 30
// FinancialServices
const Url_CategoryIds_FinancialServices UrlCategoryIds = 31
// Brokerage_Trading
const Url_CategoryIds_Brokerage_Trading UrlCategoryIds = 32
// Games
const Url_CategoryIds_Games UrlCategoryIds = 33
// Government_Legal
const Url_CategoryIds_Government_Legal UrlCategoryIds = 34
// Military
const Url_CategoryIds_Military UrlCategoryIds = 35
// Political_SocialAdvocacy
const Url_CategoryIds_Political_SocialAdvocacy UrlCategoryIds = 36
// Health
const Url_CategoryIds_Health UrlCategoryIds = 37
// Technology_Internet
const Url_CategoryIds_Technology_Internet UrlCategoryIds = 38
// SearchEngines_Portals
const Url_CategoryIds_SearchEngines_Portals UrlCategoryIds = 40
// MaliciousSources_Malnets
const Url_CategoryIds_MaliciousSources_Malnets UrlCategoryIds = 43
// MaliciousOutboundData_Botnets
const Url_CategoryIds_MaliciousOutboundData_Botnets UrlCategoryIds = 44
// JobSearch_Careers
const Url_CategoryIds_JobSearch_Careers UrlCategoryIds = 45
// News_Media
const Url_CategoryIds_News_Media UrlCategoryIds = 46
// Personals_Dating
const Url_CategoryIds_Personals_Dating UrlCategoryIds = 47
// Reference
const Url_CategoryIds_Reference UrlCategoryIds = 49
// MixedContent_PotentiallyAdult
const Url_CategoryIds_MixedContent_PotentiallyAdult UrlCategoryIds = 50
// Chat_IM_SMS
const Url_CategoryIds_Chat_IM_SMS UrlCategoryIds = 51
// Email
const Url_CategoryIds_Email UrlCategoryIds = 52
// Newsgroups_Forums
const Url_CategoryIds_Newsgroups_Forums UrlCategoryIds = 53
// Religion
const Url_CategoryIds_Religion UrlCategoryIds = 54
// SocialNetworking
const Url_CategoryIds_SocialNetworking UrlCategoryIds = 55
// FileStorage_Sharing
const Url_CategoryIds_FileStorage_Sharing UrlCategoryIds = 56
// RemoteAccessTools
const Url_CategoryIds_RemoteAccessTools UrlCategoryIds = 57
// Shopping
const Url_CategoryIds_Shopping UrlCategoryIds = 58
// Auctions
const Url_CategoryIds_Auctions UrlCategoryIds = 59
// RealEstate
const Url_CategoryIds_RealEstate UrlCategoryIds = 60
// Society_DailyLiving
const Url_CategoryIds_Society_DailyLiving UrlCategoryIds = 61
// PersonalSites
const Url_CategoryIds_PersonalSites UrlCategoryIds = 63
// Restaurants_Dining_Food
const Url_CategoryIds_Restaurants_Dining_Food UrlCategoryIds = 64
// Sports_Recreation
const Url_CategoryIds_Sports_Recreation UrlCategoryIds = 65
// Travel
const Url_CategoryIds_Travel UrlCategoryIds = 66
// Vehicles
const Url_CategoryIds_Vehicles UrlCategoryIds = 67
// Humor_Jokes
const Url_CategoryIds_Humor_Jokes UrlCategoryIds = 68
// SoftwareDownloads
const Url_CategoryIds_SoftwareDownloads UrlCategoryIds = 71
// Peer_to_Peer_P2P_
const Url_CategoryIds_Peer_to_Peer_P2P_ UrlCategoryIds = 83
// Audio_VideoClips
const Url_CategoryIds_Audio_VideoClips UrlCategoryIds = 84
// Office_BusinessApplications
const Url_CategoryIds_Office_BusinessApplications UrlCategoryIds = 85
// ProxyAvoidance
const Url_CategoryIds_ProxyAvoidance UrlCategoryIds = 86
// ForKids
const Url_CategoryIds_ForKids UrlCategoryIds = 87
// WebAds_Analytics
const Url_CategoryIds_WebAds_Analytics UrlCategoryIds = 88
// WebHosting
const Url_CategoryIds_WebHosting UrlCategoryIds = 89
// Uncategorized
const Url_CategoryIds_Uncategorized UrlCategoryIds = 90
// Suspicious
const Url_CategoryIds_Suspicious UrlCategoryIds = 92
// SexualExpression
const Url_CategoryIds_SexualExpression UrlCategoryIds = 93
// Translation
const Url_CategoryIds_Translation UrlCategoryIds = 95
// Non_Viewable_Infrastructure
const Url_CategoryIds_Non_Viewable_Infrastructure UrlCategoryIds = 96
// ContentServers
const Url_CategoryIds_ContentServers UrlCategoryIds = 97
// Placeholders
const Url_CategoryIds_Placeholders UrlCategoryIds = 98
// Other. The Domain/URL category is not mapped. See the <code>categories</code> attribute, which contains a data source specific value.
const Url_CategoryIds_Other UrlCategoryIds = 99
// Spam
const Url_CategoryIds_Spam UrlCategoryIds = 101
// PotentiallyUnwantedSoftware
const Url_CategoryIds_PotentiallyUnwantedSoftware UrlCategoryIds = 102
// DynamicDNSHost
const Url_CategoryIds_DynamicDNSHost UrlCategoryIds = 103
// E_Card_Invitations
const Url_CategoryIds_E_Card_Invitations UrlCategoryIds = 106
// Informational
const Url_CategoryIds_Informational UrlCategoryIds = 107
// Computer_InformationSecurity
const Url_CategoryIds_Computer_InformationSecurity UrlCategoryIds = 108
// InternetConnectedDevices
const Url_CategoryIds_InternetConnectedDevices UrlCategoryIds = 109
// InternetTelephony
const Url_CategoryIds_InternetTelephony UrlCategoryIds = 110
// OnlineMeetings
const Url_CategoryIds_OnlineMeetings UrlCategoryIds = 111
// MediaSharing
const Url_CategoryIds_MediaSharing UrlCategoryIds = 112
// Radio_AudioStreams
const Url_CategoryIds_Radio_AudioStreams UrlCategoryIds = 113
// TV_VideoStreams
const Url_CategoryIds_TV_VideoStreams UrlCategoryIds = 114
// Piracy_CopyrightConcerns
const Url_CategoryIds_Piracy_CopyrightConcerns UrlCategoryIds = 118
// Marijuana
const Url_CategoryIds_Marijuana UrlCategoryIds = 121

// UserRiskLevelId Values
// Risk Level ID. The normalized risk level id.

// Info
const User_RiskLevel_Info UserRiskLevelId = 0
// Low
const User_RiskLevel_Low UserRiskLevelId = 1
// Medium
const User_RiskLevel_Medium UserRiskLevelId = 2
// High
const User_RiskLevel_High UserRiskLevelId = 3
// Critical
const User_RiskLevel_Critical UserRiskLevelId = 4
// Other. The risk level is not mapped. See the <code>risk_level</code> attribute, which contains a data source specific value.
const User_RiskLevel_Other UserRiskLevelId = 99

// UserTypeId Values
// Type ID. The account type identifier.

// Unknown. The type is unknown.
const User_Type_Unknown UserTypeId = 0
// User. Regular user account.
const User_Type_User UserTypeId = 1
// Admin. Admin/root user account.
const User_Type_Admin UserTypeId = 2
// System. System account. For example, Windows computer accounts with a trailing dollar sign ($).
const User_Type_System UserTypeId = 3
// Service. Service account. For example, Windows service account.
const User_Type_Service UserTypeId = 4
// Other. The type is not mapped. See the <code>type</code> attribute, which contains a data source specific value.
const User_Type_Other UserTypeId = 99

// VendorAttributesSeverityId Values
// Severity ID. The finding severity ID, as reported by the Vendor (Finding Provider).

// Unknown. The event/finding severity is unknown.
const VendorAttributes_Severity_Unknown VendorAttributesSeverityId = 0
// Informational. Informational message. No action required.
const VendorAttributes_Severity_Informational VendorAttributesSeverityId = 1
// Low. The user decides if action is needed.
const VendorAttributes_Severity_Low VendorAttributesSeverityId = 2
// Medium. Action is required but the situation is not serious at this time.
const VendorAttributes_Severity_Medium VendorAttributesSeverityId = 3
// High. Action is required immediately.
const VendorAttributes_Severity_High VendorAttributesSeverityId = 4
// Critical. Action is required immediately and the scope is broad.
const VendorAttributes_Severity_Critical VendorAttributesSeverityId = 5
// Fatal. An error occurred but it is too late to take remedial action.
const VendorAttributes_Severity_Fatal VendorAttributesSeverityId = 6
// Other. The event/finding severity is not mapped. See the <code>severity</code> attribute, which contains a data source specific value.
const VendorAttributes_Severity_Other VendorAttributesSeverityId = 99

// VulnerabilityFixCoverageId Values
// Fix Coverage ID. The normalized identifier for fix coverage, applicable to this vulnerability. Typically useful, when there are multiple affected packages but only a subset have available fixes.

// Unknown. The fix coverage is unknown.
const Vulnerability_FixCoverage_Unknown VulnerabilityFixCoverageId = 0
// Complete. All affected packages and components have available fixes or patches to remediate the vulnerability.
const Vulnerability_FixCoverage_Complete VulnerabilityFixCoverageId = 1
// Partial. Only some of the affected packages and components have available fixes or patches, while others remain vulnerable.
const Vulnerability_FixCoverage_Partial VulnerabilityFixCoverageId = 2
// None. No fixes or patches are currently available for any of the affected packages and components.
const Vulnerability_FixCoverage_None VulnerabilityFixCoverageId = 3
// Other. The fix coverage is not mapped. See the <code>fix_coverage</code> attribute, which contains a data source specific value.
const Vulnerability_FixCoverage_Other VulnerabilityFixCoverageId = 99

// WhoisDnssecStatusId Values
// DNSSEC Status ID. Describes the normalized status of DNS Security Extensions (DNSSEC) for a domain.

// Unknown. The disposition is unknown.
const Whois_DnssecStatus_Unknown WhoisDnssecStatusId = 0
// Signed. The related domain enables the signing of DNS records using DNSSEC.
const Whois_DnssecStatus_Signed WhoisDnssecStatusId = 1
// Unsigned. The related domain does not enable the signing of DNS records using DNSSEC.
const Whois_DnssecStatus_Unsigned WhoisDnssecStatusId = 2
// Other. The DNSSEC status is not mapped. See the <code>dnssec_status</code> attribute, which contains a data source specific value.
const Whois_DnssecStatus_Other WhoisDnssecStatusId = 99

