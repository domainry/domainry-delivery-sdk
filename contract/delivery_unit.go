package contract

type DeliveryUnitPhase string
type DeliveryGateStatus string

type DeliveryUnit struct {
	ID                               string                      `json:"id"`
	Title                            string                      `json:"title"`
	DependsOn                        []string                    `json:"depends_on"`
	Phase                            DeliveryUnitPhase           `json:"phase"`
	ActiveRole                       string                      `json:"active_role,omitempty"`
	InteractionStatus                DeliveryGateStatus          `json:"interaction_status"`
	ModelStatus                      DeliveryGateStatus          `json:"model_status"`
	BackendStatus                    DeliveryGateStatus          `json:"backend_status"`
	FrontendStatus                   DeliveryGateStatus          `json:"frontend_status"`
	ContractStatus                   DeliveryGateStatus          `json:"contract_status"`
	JourneyStatus                    DeliveryGateStatus          `json:"journey_status"`
	ModelGitRevision                 string                      `json:"model_git_revision,omitempty"`
	BackendGitRevision               string                      `json:"backend_git_revision,omitempty"`
	IntegratedGitRevision            string                      `json:"integrated_git_revision,omitempty"`
	InvalidatedIntegratedGitRevision string                      `json:"invalidated_integrated_git_revision,omitempty"`
	ModelEvidence                    *BackendGuideEvidence       `json:"model_evidence,omitempty"`
	ModelRepairImpact                *ModelRepairImpact          `json:"model_repair_impact,omitempty"`
	ModelRepairImpactHistory         []ModelRepairImpact         `json:"model_repair_impact_history,omitempty"`
	ContractEvidence                 *BackendGuideEvidence       `json:"contract_evidence,omitempty"`
	JourneyEvidence                  *BackendGuideEvidence       `json:"journey_evidence,omitempty"`
	LatestGate                       *DeliveryGateResult         `json:"latest_gate,omitempty"`
	DevelopmentTodos                 []DevelopmentTodo           `json:"development_todos"`
	DevelopmentRepairItems           []DevelopmentRepairWorkItem `json:"development_repair_items"`
}

type DevelopmentTodoStatus string

type DevelopmentTodo struct {
	ID             string                     `json:"id"`
	Sequence       int                        `json:"sequence"`
	Category       string                     `json:"category"`
	SourceKind     string                     `json:"source_kind"`
	SourceID       string                     `json:"source_id"`
	Title          string                     `json:"title"`
	Detail         string                     `json:"detail"`
	Status         DevelopmentTodoStatus      `json:"status"`
	PhaseWorkItems []DevelopmentPhaseWorkItem `json:"phase_work_items"`
}

type DevelopmentPhaseWorkItem struct {
	ID       string                    `json:"id"`
	Phase    DeliveryUnitPhase         `json:"phase"`
	Status   DevelopmentTodoStatus     `json:"status"`
	Evidence []DevelopmentTodoEvidence `json:"evidence"`
}

type DevelopmentRepairWorkItem struct {
	DevelopmentPhaseWorkItem
	SourceKind string `json:"source_kind"`
	SourceID   string `json:"source_id"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
}

type DevelopmentTodoEvidence struct {
	Status       DeliveryGateStatus    `json:"status"`
	GitRevision  string                `json:"git_revision"`
	Summary      string                `json:"summary"`
	EvidenceRefs []string              `json:"evidence_refs"`
	Diagnostics  []GateDiagnostic      `json:"diagnostics"`
	BackendGuide *BackendGuideEvidence `json:"backend_guide,omitempty"`
	RecordedBy   string                `json:"recorded_by"`
	RecordedAt   int64                 `json:"recorded_at"`
}

type DeliveryGateResult struct {
	Phase        DeliveryUnitPhase     `json:"phase"`
	Status       DeliveryGateStatus    `json:"status"`
	GitRevision  string                `json:"git_revision"`
	Summary      string                `json:"summary"`
	EvidenceRefs []string              `json:"evidence_refs"`
	Diagnostics  []GateDiagnostic      `json:"diagnostics"`
	FailureOwner string                `json:"failure_owner,omitempty"`
	BackendGuide *BackendGuideEvidence `json:"backend_guide,omitempty"`
	RecordedBy   string                `json:"recorded_by"`
	RecordedAt   int64                 `json:"recorded_at"`
}

type BackendGuideEvidence struct {
	WorkspaceID                   string   `json:"workspace_id"`
	ProductID                     string   `json:"product_id"`
	FeatureRevision               uint64   `json:"feature_revision"`
	RepositoryIdentity            string   `json:"repository_identity"`
	GitRevision                   string   `json:"git_revision"`
	GitStatus                     string   `json:"git_status"`
	CheckSuite                    string   `json:"check_suite"`
	CheckVersion                  string   `json:"check_version"`
	ExecutedBy                    string   `json:"executed_by"`
	OccurredAt                    int64    `json:"occurred_at"`
	EvidenceRefs                  []string `json:"evidence_refs"`
	ModelPath                     string   `json:"model_path"`
	ModelSHA256                   string   `json:"model_sha256"`
	SingleBackendModel            bool     `json:"single_backend_model"`
	StrictModelValidation         bool     `json:"strict_model_validation"`
	CrossReferencesResolved       bool     `json:"cross_references_resolved"`
	GoBehaviorRegistry            bool     `json:"go_behavior_registry"`
	NoExecutableBehaviorJSON      bool     `json:"no_executable_behavior_json"`
	ProjectHTTP                   bool     `json:"project_http"`
	HandlerUnitOfWork             bool     `json:"handler_unit_of_work"`
	HandlerIdempotency            bool     `json:"handler_idempotency"`
	DefinitionsRegistered         bool     `json:"definitions_registered"`
	RuntimeBootstrap              bool     `json:"runtime_bootstrap"`
	NoProjectSchemaSQL            bool     `json:"no_project_schema_sql"`
	BackendGoModOnly              bool     `json:"backend_go_mod_only"`
	NoRootGoMod                   bool     `json:"no_root_go_mod"`
	NoGoWork                      bool     `json:"no_go_work"`
	NoCompilerBuilder             bool     `json:"no_compiler_builder"`
	NoGeneratedRuntimeContract    bool     `json:"no_generated_runtime_contract"`
	AuthWorkspacePermission       bool     `json:"auth_workspace_permission"`
	DataAuditPersistence          bool     `json:"data_audit_persistence"`
	EmptyDatabaseInitPassed       bool     `json:"empty_database_init_passed"`
	SameModelRestartPassed        bool     `json:"same_model_restart_passed"`
	IncrementalModelRestartPassed bool     `json:"incremental_model_restart_passed"`
	HistoricalSourceContract      bool     `json:"historical_source_contract"`
	ModelContractPresent          bool     `json:"model_contract_present"`
	RuntimeEntrypointPresent      bool     `json:"runtime_entrypoint_present"`
	BackendModulePresent          bool     `json:"backend_module_present"`
	FrontendPackagePresent        bool     `json:"frontend_package_present"`
	FrontendProjectClientPresent  bool     `json:"frontend_project_client_present"`
	SourceRevisionUnchanged       bool     `json:"source_revision_unchanged"`
	MockJourneyPassed             bool     `json:"mock_journey_passed"`
	RuntimeJourneyPassed          bool     `json:"runtime_journey_passed"`
}

type GateDiagnostic struct {
	Code        string `json:"code"`
	Severity    string `json:"severity"`
	Path        string `json:"path"`
	Message     string `json:"message"`
	Owner       string `json:"owner"`
	Category    string `json:"category"`
	Remediation string `json:"remediation,omitempty"`
}
