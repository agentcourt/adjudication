# Theorems

This catalog lists source declarations.  The `Proofs` library in [the Lake configuration](../engine/lakefile.toml) determines which modules the `Proofs` build checks.

| Theorem | File | Importance | Comment |
|---|---|---|---|
| `acceptedReplayCertificate_judgment_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_judgment_outcome_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_juror_failure_hung_jury_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_juror_failure_hung_jury_outcome_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_juror_failure_verdict_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_juror_failure_verdict_outcome_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_reachableFrom` | `Proofs/Replay.lean` |  |  |
| `acceptedReplayCertificate_status_closed_facts` | `Proofs/CertificateFacts.lean` |  |  |
| `acceptedReplayCertificate_status_closed_outcome_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_terminal_facts` | `Proofs/CertificateFacts.lean` |  |  |
| `acceptedReplayCertificate_verdict_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `acceptedReplayCertificate_verdict_outcome_facts` | `Proofs/CertificateOutcomeFacts.lean` |  |  |
| `appendDocket_preserves_hung_jury` | `Proofs/StateNonInterference.lean` | low |  |
| `appendDocket_preserves_jury_verdict` | `Proofs/StateNonInterference.lean` | low |  |
| `appendDocket_preserves_phase` | `Proofs/StateNonInterference.lean` | low |  |
| `appendDocket_preserves_status` | `Proofs/StateNonInterference.lean` | low |  |
| `appendDocket_preserves_trial_mode` | `Proofs/StateNonInterference.lean` | low |  |
| `appendTrace_preserves_hung_jury` | `Proofs/StateNonInterference.lean` | low |  |
| `appendTrace_preserves_jury_verdict` | `Proofs/StateNonInterference.lean` | low |  |
| `appendTrace_preserves_phase` | `Proofs/StateNonInterference.lean` | low |  |
| `appendTrace_preserves_status` | `Proofs/StateNonInterference.lean` | low |  |
| `appendTrace_preserves_trial_mode` | `Proofs/StateNonInterference.lean` | low |  |
| `append_last_current_opportunity_partitions_roles_and_seals_after_closure` | `Proofs/OpportunityClosure.lean` | high | Combines priority selection, role partition, and case closure at the public boundary. |
| `applyDecisionAtOpportunity_pass_success_shape` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecisionAtOpportunity_tool_success_confined` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecisionAtOpportunity_tool_success_exact_action` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecision_closed_case_returns_no_current_opportunity` | `Proofs/DecisionConfinement.lean` | medium | Shows that the decision boundary respects case closure directly. |
| `applyDecision_conflicting_required_payload_returns_constraint_code` | `Proofs/ApplyDecision.lean` | low |  |
| `applyDecision_current_role_partition_when_append_last_target_is_current` | `Proofs/OpportunityConfinement.lean` | low |  |
| `applyDecision_defective_filed_case_emits_judge_dismissal` | `Proofs/JurisdictionFlow.lean` | medium | Shows that the public decision boundary emits the expected jurisdiction-dismissal action in the defective filed case. |
| `applyDecision_defective_jurisdiction_emits_expected_action` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecision_defective_jurisdiction_then_step_stops` | `Proofs/DecisionConfinement.lean` | medium | Shows that the accepted dismissal action closes the case and stops the engine on the next query. |
| `applyDecision_disallowed_tool_returns_tool_not_allowed_code` | `Proofs/ApplyDecision.lean` | low |  |
| `applyDecision_missing_tool_name_returns_missing_tool_name_code` | `Proofs/ApplyDecision.lean` | low |  |
| `applyDecision_pass_success_has_no_action` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecision_pass_success_shape` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecision_rule56_pass_closes_window` | `Proofs/ApplyDecision.lean` | medium | Shows that a valid Rule 56 pass changes later availability, not just immediate output. |
| `applyDecision_stale_state_version_returns_stale_code` | `Proofs/ApplyDecision.lean` | low |  |
| `applyDecision_tool_applies_fixed_payload_defaults` | `Proofs/ApplyDecision.lean` | medium | Shows that fixed payload defaults are inserted before execution at the public decision boundary. |
| `applyDecision_tool_success_confined` | `Proofs/DecisionConfinement.lean` | high | Shows that the decision boundary cannot change role, tool, or payload outside the selected opportunity. |
| `applyDecision_tool_success_exact_action` | `Proofs/DecisionConfinement.lean` | high | Shows that an accepted tool decision yields exactly the executable action selected by the current opportunity. |
| `applyDecision_tool_success_has_no_state_update` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecision_tool_success_when_append_last_target_is_current` | `Proofs/OpportunityConfinement.lean` | low |  |
| `applyDecision_valid_pass_records_state` | `Proofs/ApplyDecision.lean` | medium | Shows the public pass path updates state only through pass bookkeeping. |
| `applyDecision_without_current_opportunity_returns_no_current_code` | `Proofs/ApplyDecision.lean` | low |  |
| `applyDecision_wrong_role_of_current_opportunity_returns_wrong_role` | `Proofs/DecisionConfinement.lean` | low |  |
| `applyDecision_wrong_role_returns_wrong_role_code` | `Proofs/ApplyDecision.lean` | low |  |
| `applyDecision_wrong_role_when_append_last_target_is_current` | `Proofs/OpportunityConfinement.lean` | high | Shows that once selection fixes the current opportunity, every other role is rejected. |
| `assignOpportunityIds_preserves_length` | `Proofs/OrchestrationCore.lean` |  |  |
| `availableActions_closed_returns_empty` | `Proofs/OrchestrationCore.lean` | low |  |
| `availableOpportunities_nil_when_case_closed` | `Proofs/OrchestrationCore.lean` | medium | Shows that closure removes the entire opportunity set, not just the selected entry. |
| `canAdvance_chargeConference_to_closings` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_closings_to_juryCharge` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_closings_to_verdictReturn` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_defenseCase_to_chargeConference` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_deliberation_to_verdictReturn` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_juryCharge_to_deliberation` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_none_to_openings` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_openings_to_plaintiffCase` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_plaintiffCase_to_defenseCase` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canAdvance_verdictReturn_to_postVerdict` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `canTransitionStatusV1_true_implies_current_ne_next` | `Proofs/StatusBasics.lean` | trivial |  |
| `canTransitionStatusV1_true_implies_current_not_closed` | `Proofs/StatusBasics.lean` | trivial |  |
| `canTransitionStatusV1_true_implies_next_not_filed` | `Proofs/StatusBasics.lean` | trivial |  |
| `cannot_advance_defenseCase_to_openings` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `cannot_advance_postVerdict_to_deliberation` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `cannot_advance_trial_to_voirDire` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `cannot_advance_verdictReturn_to_plaintiffCase` | `Proofs/PhaseTransitionPlan.lean` | trivial |  |
| `certificateStateOrDefault_ok` | `Proofs/CertificateFacts.lean` |  |  |
| `chooseOverride_isSome` | `Proofs/OverrideBasics.lean` | trivial |  |
| `chooseOverride_keeps_existing_on_lower_specificity` | `Proofs/OverrideBasics.lean` | trivial |  |
| `chooseOverride_none_is_candidate` | `Proofs/OverrideBasics.lean` | trivial |  |
| `chooseOverride_prefers_higher_specificity` | `Proofs/OverrideBasics.lean` | trivial |  |
| `chooseOverride_tie_prefers_candidate_when_not_older` | `Proofs/OverrideBasics.lean` | trivial |  |
| `chooseOverride_tie_prefers_existing_when_candidate_older` | `Proofs/OverrideBasics.lean` | trivial |  |
| `contemptCountFor_incrementContemptCount` | `Proofs/Contempt.lean` | low |  |
| `contemptCountFor_incrementContemptCount_ge` | `Proofs/Contempt.lean` | low |  |
| `contemptCountFor_incrementContemptCount_le_sum_plus_one` | `Proofs/Contempt.lean` | low |  |
| `contemptCountFor_le_sumContemptCounts` | `Proofs/Contempt.lean` | low |  |
| `contemptCountFor_other_unchanged` | `Proofs/Contempt.lean` | low |  |
| `contemptCountFor_target_increment` | `Proofs/Contempt.lean` | low |  |
| `contemptCountFor_target_positive_after_increment` | `Proofs/Contempt.lean` | low |  |
| `countDisallowedVoirDireQuestionsFrom_counts_rejected_questions_on_sample` | `Proofs/RecentVoirDireLimits.lean` |  |  |
| `currentOpenOpportunity_defective_filed_case_eq_named_opportunity` | `Proofs/JurisdictionFlow.lean` | low |  |
| `currentOpenOpportunity_defective_filed_case_selects_judge_dismissal` | `Proofs/JurisdictionFlow.lean` | medium | Shows the actual current opportunity in a defective filed case, not just a candidate list. |
| `currentOpenOpportunity_none_when_case_closed` | `Proofs/OrchestrationCore.lean` | medium | Shows that closure eliminates the selector result used by the decision boundary. |
| `currentOpenOpportunity_of_available_append_last_if_no_passes` | `Proofs/OpportunitySelection.lean` | low |  |
| `decide_juror_for_cause_challenge_granted_reduces_candidate_count_on_sample` | `Proofs/RecentJurySelection.lean` | medium | Shows that a granted for-cause ruling changes panel size in the expected way and records the targeted juror as excused for cause. |
| `defectiveFiledOpportunityForFlow_shape` | `Proofs/JurisdictionFlow.lean` | low |  |
| `defective_filed_case_confinement` | `Proofs/JurisdictionFlow.lean` | high | Shows that jurisdiction dismissal outranks Rule 12 while preserving formal confinement of later acts. |
| `defective_filed_case_dismissal_blocks_later_rule12_decision` | `Proofs/JurisdictionFlow.lean` | medium | Shows that later merits attempts fail once jurisdiction dismissal closes the case. |
| `defective_filed_case_dismissal_then_stops` | `Proofs/JurisdictionFlow.lean` | medium | Shows the end-to-end filed-case path: jurisdiction dismissal closes the case and stops opportunity generation. |
| `defective_filed_case_rule12_available_but_not_actionable` | `Proofs/JurisdictionFlow.lean` | low |  |
| `deriveVerdictFromJurorVotes_adjusts_threshold_after_failed_juror` | `Proofs/RecentVerdictDerivation.lean` |  |  |
| `deriveVerdictFromJurorVotes_defendant_majority_zeroes_damages` | `Proofs/RecentVerdictDerivation.lean` | medium | Shows that a defense verdict carries zero damages even if some jurors proposed plaintiff-side amounts. |
| `deriveVerdictFromJurorVotes_none_when_current_round_vote_missing` | `Proofs/RecentVerdictDerivation.lean` | high | Shows that verdict derivation cannot run until every sworn juror has cast a ballot in the current round. |
| `deriveVerdictFromJurorVotes_nonstable_split_advances_round` | `Proofs/RecentVerdictDerivation.lean` | medium | Shows that the jury gets another ballot round when the split is still moving and no side has reached the threshold. |
| `deriveVerdictFromJurorVotes_plaintiff_majority_is_order_invariant_on_sample` | `Proofs/RecentVerdictDerivation.lean` | medium | Checks that vote storage order does not affect the representative plaintiff-majority verdict. |
| `deriveVerdictFromJurorVotes_plaintiff_majority_uses_plaintiff_mean` | `Proofs/RecentVerdictDerivation.lean` | medium | Defines the plaintiff-side damages aggregation rule: the verdict amount is the mean of plaintiff-vote damages. |
| `deriveVerdictFromJurorVotes_stable_split_declares_hung_jury` | `Proofs/RecentVerdictDerivation.lean` | high | Captures the deliberation stop rule: an unchanged split in consecutive rounds produces a hung jury. |
| `effectiveLimitValue_no_overrides_eq_policy` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `effectiveLimitValue_single_override_applies_eq_override` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `effectiveLimitValue_single_override_mismatched_key_eq_policy` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `effectiveLimitValue_single_override_not_applicable_eq_policy` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `effectiveLimitValue_two_overrides_first_kept_when_second_lower_specificity` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `effectiveLimitValue_two_overrides_second_wins_on_higher_specificity` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `effectiveLimitValue_unknown_key_error` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `elapsedDaysBetween_diff_when_response_not_precedes_service` | `Proofs/TimeBasics.lean` | trivial |  |
| `elapsedDaysBetween_diff_when_service_le_response` | `Proofs/TimeBasics.lean` | trivial |  |
| `elapsedDaysBetween_of_ordinalDay_ok` | `Proofs/TimeBasics.lean` | trivial |  |
| `elapsedDaysBetween_self_of_ordinalDay_exists` | `Proofs/TimeBasics.lean` | trivial |  |
| `elapsedDaysBetween_self_of_ordinalDay_ok` | `Proofs/TimeBasics.lean` | trivial |  |
| `elapsedDaysBetween_zero_when_response_precedes_service` | `Proofs/TimeBasics.lean` | trivial |  |
| `empanelSelectedJurors_marks_J1_excused_on_sample` | `Proofs/RecentJurySelection.lean` | low |  |
| `empanelSelectedJurors_marks_J2_sworn_on_sample` | `Proofs/RecentJurySelection.lean` | low |  |
| `empanelSelectedJurors_marks_J4_sworn_on_sample` | `Proofs/RecentJurySelection.lean` | low |  |
| `empanelSelectedJurors_preserves_identity_projection_on_sample` | `Proofs/RecentJurySelection.lean` | medium | Shows that empanelment preserves juror identity fields, which is the core invariant for the persona-driven jury model. |
| `enforceMeasuredLimit_error_of_effectiveLimitValue_ok_gt` | `Proofs/LimitBasics.lean` | trivial |  |
| `enforceMeasuredLimit_exhibits_error_of_no_overrides_gt` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `enforceMeasuredLimit_exhibits_ok_of_no_overrides` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `enforceMeasuredLimit_no_overrides_ok_of_policy` | `Proofs/EffectiveLimitBasics.lean` | trivial |  |
| `enforceMeasuredLimit_ok_implies_attempted_le` | `Proofs/LimitBasics.lean` | trivial |  |
| `enforceMeasuredLimit_ok_of_effectiveLimitValue_ok` | `Proofs/LimitBasics.lean` | trivial |  |
| `filedCandidates_offers_enter_default_judgment_after_default` | `Proofs/AvailableActionsPretrial.lean` | low |  |
| `filedCandidates_offers_enter_default_when_answer_missing` | `Proofs/AvailableActionsPretrial.lean` | low |  |
| `filedCandidates_offers_file_complaint_when_missing` | `Proofs/AvailableActionsPretrial.lean` | low |  |
| `filedCandidates_offers_rule12_when_complaint_unanswered` | `Proofs/AvailableActionsPretrial.lean` | medium | Shows the filed-phase generator exposes Rule 12 at the correct early stage. |
| `filedCandidates_rule11_motion_not_offered_after_correction` | `Proofs/AvailableActionsPretrial.lean` | low |  |
| `filedCandidates_rule11_motion_requires_notice_and_no_correction` | `Proofs/AvailableActionsPretrial.lean` | low |  |
| `incrementContemptCount_length` | `Proofs/Contempt.lean` | low |  |
| `initializeCase_rejects_already_initialized_case` | `Proofs/InitializeCase.lean` | low |  |
| `initializeCase_requires_nonempty_summary` | `Proofs/InitializeCase.lean` | low |  |
| `initializeCase_requires_plaintiff_filed_by` | `Proofs/InitializeCase.lean` | low |  |
| `initializeCase_success_records_core_complaint_effects` | `Proofs/InitializeCase.lean` | medium | Shows that case initialization installs the complaint, docket entry, and initial trace coherently. |
| `initializeCase_success_seeds_attachment_record` | `Proofs/InitializeCase.lean` | medium | Shows that complaint attachments enter state at initialization rather than through later scripted turns. |
| `isRule59Timely_false_iff_elapsed_gt` | `Proofs/RuleWindows.lean` | trivial |  |
| `isRule59Timely_of_elapsedDaysBetween_ok` | `Proofs/RuleWindows.lean` | trivial |  |
| `isRule59Timely_true_iff_elapsed_le` | `Proofs/RuleWindows.lean` | trivial |  |
| `isRule60Timely_limited_ground_of_elapsedDaysBetween_ok` | `Proofs/RuleWindows.lean` | trivial |  |
| `isRule60Timely_unlimited_ground_true` | `Proofs/RuleWindows.lean` | trivial |  |
| `judgmentEligible_bench_with_hung_false` | `Proofs/JudgmentEligibility.lean` | low |  |
| `judgmentEligible_bench_without_hung_true` | `Proofs/JudgmentEligibility.lean` | low |  |
| `judgmentEligible_jury_defendant_verdict_true` | `Proofs/JudgmentEligibility.lean` | low |  |
| `judgmentEligible_jury_hung_false` | `Proofs/JudgmentEligibility.lean` | low |  |
| `judgmentEligible_jury_invalid_verdict_token_false` | `Proofs/JudgmentEligibility.lean` | low |  |
| `judgmentEligible_jury_pending_false` | `Proofs/JudgmentEligibility.lean` | low |  |
| `judgmentEligible_jury_plaintiff_verdict_true` | `Proofs/JudgmentEligibility.lean` | low |  |
| `nextOpportunity_closed_stops_with_reason` | `Proofs/OrchestrationCore.lean` | low |  |
| `nextOpportunity_defective_filed_case_selects_judge_dismissal` | `Proofs/JurisdictionFlow.lean` | medium | Shows that the selector prioritizes the judge's jurisdiction duty in a defective filed case. |
| `nextOpportunity_defective_filed_case_without_judge_dismissal_selects_rule12` | `Proofs/JurisdictionFlow.lean` | low |  |
| `nextOpportunity_hung_jury_post_verdict_closes_case` | `Proofs/RecentJudgment.lean` |  |  |
| `nextOpportunity_internationalClaw_filed_case_selects_defendant_rule12` | `Proofs/RecentCourtProfiles.lean` | high | Shows the operational effect of the Claw profile in the live opportunity stream: defendant Rule 12 remains, but jurisdiction dismissal disappears. |
| `nextOpportunity_of_available_append_last_if_no_passes` | `Proofs/OpportunitySelection.lean` | low |  |
| `nextOpportunity_opportunity_eq_currentOpenOpportunity` | `Proofs/OrchestrationCore.lean` | medium | Connects the public next-opportunity API to the underlying selector. |
| `nextOpportunity_terminal_iff_no_currentOpenOpportunity` | `Proofs/OrchestrationCore.lean` | medium | Characterizes termination in terms of the open-opportunity selector. |
| `nextOpportunity_terminal_when_case_closed` | `Proofs/OrchestrationCore.lean` | medium | Captures the shutdown property used by the runner: closed cases expose no further opportunity. |
| `nextOpportunity_unitedStatesDistrict_filed_case_selects_jurisdiction_dismissal` | `Proofs/RecentCourtProfiles.lean` | high | Shows the federal-side contrast: defective diversity pleading still puts the judge dismissal opportunity ahead of the defendant pleading choice. |
| `normalizePartyToken_claimant` | `Proofs/Party.lean` | trivial |  |
| `normalizePartyToken_defence` | `Proofs/Party.lean` | trivial |  |
| `normalizePartyToken_defendant_fixed` | `Proofs/Party.lean` | trivial |  |
| `normalizePartyToken_defense` | `Proofs/Party.lean` | trivial |  |
| `normalizePartyToken_idempotent_on_normalized` | `Proofs/Party.lean` | trivial |  |
| `normalizePartyToken_output_classification` | `Proofs/Party.lean` | trivial |  |
| `normalizePartyToken_plaintiff_fixed` | `Proofs/Party.lean` | trivial |  |
| `openOpportunities_defective_filed_case_keep_rule12_while_selecting_judge` | `Proofs/JurisdictionFlow.lean` | medium | Shows that Rule 12 remains available even while the selector chooses jurisdiction dismissal first. |
| `openOpportunities_internationalClaw_have_no_jurisdiction_dismissal` | `Proofs/RecentCourtProfiles.lean` | medium | Rules out the unwanted jurisdiction-dismissal tool directly in the open opportunity set. |
| `optionalRule12Opportunity_is_defendant_passable` | `Proofs/ApplyDecision.lean` | low |  |
| `optionalRule56Opportunity_is_defendant_passable` | `Proofs/ApplyDecision.lean` | low |  |
| `overrideSpecificity_le_two` | `Proofs/OverrideBasics.lean` | trivial |  |
| `passing_last_voir_dire_question_still_leaves_next_opportunity` | `Proofs/RecentJurySelection.lean` |  |  |
| `plaintiff_evidence_exposes_offer_or_rest_below_limit` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `plaintiff_evidence_exposes_rest_only_at_limit` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `plaintiff_evidence_removes_offer_at_limit` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `policyLimitValue_exhibits_eq_max` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `postJudgmentCandidates_offers_resolve_rule59_when_pending` | `Proofs/AvailableActionsPostJudgment.lean` | low |  |
| `postJudgmentCandidates_offers_rule59_when_missing` | `Proofs/AvailableActionsPostJudgment.lean` | low |  |
| `postJudgmentCandidates_offers_rule60_default_judgment_track` | `Proofs/AvailableActionsPostJudgment.lean` | low |  |
| `postJudgmentCandidates_offers_rule60_general_track` | `Proofs/AvailableActionsPostJudgment.lean` | low |  |
| `postJudgmentCandidates_offers_supersedeas_then_stay_then_lift` | `Proofs/AvailableActionsPostJudgment.lean` | low |  |
| `pretrialCandidates_offers_decide_rule37_when_motion_pending` | `Proofs/AvailableActionsPretrial.lean` | low |  |
| `pretrialCandidates_offers_respond_rfp_when_served_pending` | `Proofs/AvailableActionsPretrial.lean` | low |  |
| `ready_voir_dire_panel_exposes_empanelment_boundary` | `Proofs/RecentJurySelection.lean` | high | Shows that once questionnaires and oral questioning are complete for every remaining candidate, the judge can empanel the jury. |
| `reopenRule56Windows_restores_eligibility` | `Proofs/Rule56Eligibility.lean` | medium | Shows that reopening the Rule 56 window restores eligibility when the ordinary prerequisites still hold. |
| `replayCertificate_success_components` | `Proofs/Replay.lean` |  |  |
| `replayCertificate_success_reachableFrom` | `Proofs/Replay.lean` |  |  |
| `replayReachableFrom_replayTransitions_exists` | `Proofs/Replay.lean` |  |  |
| `replayTransitions_concat_ok` | `Proofs/Replay.lean` |  |  |
| `replayTransitions_success_reachableFrom` | `Proofs/Replay.lean` |  |  |
| `replayTransitions_success_reachableFrom_of_base` | `Proofs/Replay.lean` |  |  |
| `rule12GroundSummary_internationalClaw_omits_subject_matter_jurisdiction` | `Proofs/RecentCourtProfiles.lean` | low |  |
| `rule56WindowEligible_false_when_window_closed` | `Proofs/Rule56Eligibility.lean` | low |  |
| `rule56WindowEligible_true_when_prerequisites_hold` | `Proofs/Rule56Eligibility.lean` | medium | Captures the exact objective prerequisites for Rule 56 eligibility. |
| `rule56_pass_persists_until_amended_complaint` | `Proofs/Rule56Lifecycle.lean` | medium | Shows that Rule 56 window closure persists across unrelated pretrial activity and reopens only on amendment. |
| `rule60GroundHasOneYearLimit_true_iff` | `Proofs/RuleWindows.lean` | trivial |  |
| `sample_closed_certificate_facts` | `Proofs/CertificateExamples.lean` |  |  |
| `sample_closed_certificate_replay` | `Proofs/CertificateExamples.lean` |  |  |
| `sample_closed_certificate_replay_bool` | `Proofs/CertificateExamples.lean` |  |  |
| `sample_closed_certificate_status` | `Proofs/CertificateExamples.lean` |  |  |
| `sample_closed_certificate_terminal` | `Proofs/CertificateExamples.lean` |  |  |
| `sample_judgment_certificate_accounted` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_judgment_certificate_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_judgment_certificate_outcome_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_judgment_certificate_replay` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_judgment_certificate_replay_bool` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_certificate_accounted` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_certificate_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_certificate_outcome_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_certificate_replay` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_certificate_replay_bool` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_certificate_transition_recorded` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_hung_jury_certificate_accounted` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_hung_jury_certificate_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_hung_jury_certificate_outcome_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_hung_jury_certificate_replay` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_hung_jury_certificate_replay_bool` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_juror_timeout_hung_jury_certificate_transition_recorded` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_verdict_certificate_accounted` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_verdict_certificate_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_verdict_certificate_outcome_facts` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_verdict_certificate_replay` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `sample_verdict_certificate_replay_bool` | `Proofs/CertificateOutcomeExamples.lean` |  |  |
| `selectLowestPriorityOpportunity_append_last_if_strictly_lower` | `Proofs/OpportunitySelection.lean` | low |  |
| `selectLowestPriorityOpportunity_empty_none` | `Proofs/OrchestrationCore.lean` | low |  |
| `selectLowestPriorityOpportunity_prefers_lower_priority_value` | `Proofs/OrchestrationCore.lean` | low |  |
| `step_accept_rule68_only_offeree_may_accept` | `Proofs/Rule68.lean` | low |  |
| `step_accept_rule68_requires_index_or_id` | `Proofs/Rule68.lean` | low |  |
| `step_accept_rule68_success_sets_status_judgment_entered` | `Proofs/Rule68.lean` | low |  |
| `step_add_bench_conclusion_appends_entry` | `Proofs/BenchReasoning.lean` | low |  |
| `step_add_bench_conclusion_requires_trial_status` | `Proofs/BenchReasoning.lean` | low |  |
| `step_add_bench_finding_appends_entry` | `Proofs/BenchReasoning.lean` | low |  |
| `step_add_bench_finding_requires_trial_status` | `Proofs/BenchReasoning.lean` | low |  |
| `step_amended_complaint_after_initial_disclosures_reopens_rule56` | `Proofs/Rule56Lifecycle.lean` | low |  |
| `step_decide_rule11_denied_cannot_include_sanction` | `Proofs/Rule11.lean` | low |  |
| `step_decide_rule11_denied_without_sanction_records_order` | `Proofs/Rule11.lean` | low |  |
| `step_decide_rule11_granted_monetary_requires_amount` | `Proofs/Rule11.lean` | low |  |
| `step_decide_rule12_granted_failure_to_state_a_claim_closes_case` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule12_rejects_conflicting_prejudice_and_amend` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule12_rejects_invalid_disposition` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule12_requires_jurisdiction_basis_rejected` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule12_requires_matching_ground` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule12_requires_missing_elements` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule12_requires_motion` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule12_requires_standing_component` | `Proofs/Rule12.lean` | low |  |
| `step_decide_rule37_denied_cannot_include_sanctions` | `Proofs/Rule37.lean` | low |  |
| `step_decide_rule37_fees_requires_positive_amount` | `Proofs/Rule37.lean` | low |  |
| `step_decide_rule37_records_order_when_valid` | `Proofs/Rule37.lean` | low |  |
| `step_decide_rule37_requires_existing_motion` | `Proofs/Rule37.lean` | low |  |
| `step_decide_voir_dire_question_disallowed_increments_count_and_stores_reason_on_sample` | `Proofs/RecentVoirDireLimits.lean` |  |  |
| `step_deliver_jury_instructions_records_docket` | `Proofs/JuryInstructions.lean` | low |  |
| `step_deliver_jury_instructions_requires_settlement` | `Proofs/JuryInstructions.lean` | low |  |
| `step_dismiss_rule41_closes_case` | `Proofs/CaseDisposition.lean` | low |  |
| `step_enter_default_judgment_rejects_invalid_against_party` | `Proofs/DefaultJudgment.lean` | low |  |
| `step_enter_default_judgment_success_records_docket` | `Proofs/DefaultJudgment.lean` | low |  |
| `step_enter_default_judgment_success_sets_status` | `Proofs/DefaultJudgment.lean` | low |  |
| `step_enter_judgment_from_jury_verdict_sets_amount_and_status` | `Proofs/RecentJudgment.lean` | high | Closes the loop from jury verdict to final judgment: the verdict amount becomes the monetary judgment and the case reaches judgment_entered. |
| `step_enter_local_rule_override_assigns_default_id_when_blank` | `Proofs/LocalRuleOverrideStep.lean` | low |  |
| `step_enter_local_rule_override_records_docket` | `Proofs/LocalRuleOverrideStep.lean` | low |  |
| `step_enter_local_rule_override_rejects_non_judge` | `Proofs/LocalRuleOverrideStep.lean` | low |  |
| `step_enter_local_rule_override_respects_explicit_id` | `Proofs/LocalRuleOverrideStep.lean` | low |  |
| `step_enter_partial_judgment_requires_nonempty_issues` | `Proofs/CaseDisposition.lean` | low |  |
| `step_enter_partial_judgment_requires_pretrial` | `Proofs/CaseDisposition.lean` | low |  |
| `step_enter_partial_judgment_sets_positive_monetary_amount` | `Proofs/CaseDisposition.lean` | low |  |
| `step_enter_protective_order_records_docket` | `Proofs/ProtectiveOrders.lean` | low |  |
| `step_enter_protective_order_rejects_duplicate_order_id` | `Proofs/ProtectiveOrders.lean` | low |  |
| `step_enter_protective_order_requires_nonempty_allowed_roles` | `Proofs/ProtectiveOrders.lean` | low |  |
| `step_enter_settlement_consent_enters_judgment_even_zero` | `Proofs/CaseDisposition.lean` | low |  |
| `step_enter_settlement_positive_enters_judgment` | `Proofs/CaseDisposition.lean` | low |  |
| `step_enter_settlement_zero_without_consent_closes_case` | `Proofs/CaseDisposition.lean` | low |  |
| `step_evaluate_rule68_records_cost_shift_docket` | `Proofs/Rule68.lean` | low |  |
| `step_evaluate_rule68_requires_index_or_id` | `Proofs/Rule68.lean` | low |  |
| `step_file_bench_opinion_records_docket` | `Proofs/BenchReasoning.lean` | low |  |
| `step_file_rule12_requires_filed_or_pretrial` | `Proofs/Rule12.lean` | low |  |
| `step_file_rule12_unavailable_after_answer` | `Proofs/Rule12.lean` | low |  |
| `step_file_rule37_checks_interrogatory_set_range` | `Proofs/Rule37.lean` | low |  |
| `step_file_rule37_rejects_invalid_discovery_type` | `Proofs/Rule37.lean` | low |  |
| `step_file_rule37_target_must_be_opposing_party` | `Proofs/Rule37.lean` | low |  |
| `step_file_rule59_enforces_timeliness` | `Proofs/PostJudgmentMotions.lean` | low |  |
| `step_file_rule59_requires_judgment_date` | `Proofs/PostJudgmentMotions.lean` | low |  |
| `step_file_rule60_enforces_one_year_window_for_60b1_to_60b3` | `Proofs/PostJudgmentMotions.lean` | low |  |
| `step_file_rule60_requires_judgment_date` | `Proofs/PostJudgmentMotions.lean` | low |  |
| `step_finalize_interrogatories_requires_prior_service` | `Proofs/Interrogatories.lean` | low |  |
| `step_initial_disclosures_after_rule56_pass_keeps_rule56_unavailable` | `Proofs/Rule56Lifecycle.lean` | low |  |
| `step_initial_disclosures_after_rule56_pass_preserves_closed_window` | `Proofs/Rule56Lifecycle.lean` | low |  |
| `step_jurisdiction_dismissal_blocks_next_opportunity` | `Proofs/JurisdictionDismissal.lean` | medium | Connects jurisdiction dismissal to the public opportunity boundary. |
| `step_jurisdiction_dismissal_closes_case_and_records_docket` | `Proofs/JurisdictionDismissal.lean` | medium | Shows that a jurisdiction dismissal has the expected closure and record effects. |
| `step_jurisdiction_dismissal_requires_reasoning` | `Proofs/JurisdictionDismissal.lean` | low |  |
| `step_lift_protective_order_records_docket` | `Proofs/ProtectiveOrders.lean` | low |  |
| `step_lift_protective_order_requires_existing_order` | `Proofs/ProtectiveOrders.lean` | low |  |
| `step_lift_protective_order_requires_order_id` | `Proofs/ProtectiveOrders.lean` | low |  |
| `step_lift_stay_records_lift_entry_when_valid` | `Proofs/Stays.lean` | low |  |
| `step_lift_stay_rejects_already_lifted` | `Proofs/Stays.lean` | low |  |
| `step_lift_stay_requires_existing_stay` | `Proofs/Stays.lean` | low |  |
| `step_lift_stay_requires_in_order_resolution` | `Proofs/Stays.lean` | low |  |
| `step_make_rule68_rejects_invalid_offeree` | `Proofs/Rule68.lean` | low |  |
| `step_offer_exhibit_increments_count_within_limit_on_sample` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `step_offer_exhibit_rejects_when_limit_reached_on_sample` | `Proofs/RecentExhibitLimits.lean` |  |  |
| `step_order_discretionary_stay_records_docket` | `Proofs/Stays.lean` | low |  |
| `step_post_supersedeas_bond_records_docket` | `Proofs/Stays.lean` | low |  |
| `step_propose_jury_instruction_requires_charge_conference` | `Proofs/JuryInstructions.lean` | low |  |
| `step_record_voir_dire_question_rejects_when_disallow_limit_reached_on_sample` | `Proofs/RecentVoirDireLimits.lean` |  |  |
| `step_resolve_rule59_must_be_in_order` | `Proofs/PostJudgmentMotions.lean` | low |  |
| `step_resolve_rule59_requires_existing_motion` | `Proofs/PostJudgmentMotions.lean` | low |  |
| `step_resolve_rule60_records_order_when_valid` | `Proofs/PostJudgmentMotions.lean` | low |  |
| `step_respond_interrogatory_item_requires_prior_service` | `Proofs/Interrogatories.lean` | low |  |
| `step_serve_interrogatories_enforces_local_rule_limit` | `Proofs/Interrogatories.lean` | low |  |
| `step_serve_interrogatories_requires_pretrial` | `Proofs/Interrogatories.lean` | low |  |
| `step_settle_jury_instructions_records_docket` | `Proofs/JuryInstructions.lean` | low |  |
| `step_settle_jury_instructions_requires_jury_charge` | `Proofs/JuryInstructions.lean` | low |  |
| `step_settle_jury_instructions_requires_proposal` | `Proofs/JuryInstructions.lean` | low |  |
| `step_transition_case_filed_to_pretrial_succeeds` | `Proofs/TransitionCase.lean` | low |  |
| `step_transition_case_rejects_invalid_status` | `Proofs/TransitionCase.lean` | low |  |
| `step_transition_case_rejects_invalid_transition` | `Proofs/TransitionCase.lean` | low |  |
| `step_transition_case_trial_to_judgment_rejects_hung` | `Proofs/TransitionCase.lean` | low |  |
| `step_transition_case_trial_to_judgment_requires_verdict` | `Proofs/TransitionCase.lean` | low |  |
| `step_transition_case_trial_to_judgment_succeeds_with_verdict` | `Proofs/TransitionCase.lean` | low |  |
| `strike_juror_peremptorily_reduces_candidate_count_on_sample` | `Proofs/RecentJurySelection.lean` | medium | Shows that a peremptory strike removes exactly one candidate from the panel and records the targeted juror as struck. |
| `subjectMatterJurisdictionFaciallyDefective_unitedStatesDistrict_detects_defective_diversity` | `Proofs/RecentCourtProfiles.lean` | medium | Shows that the federal profile still treats residence-only diversity pleading and a $108 amount as facially defective. |
| `sumContemptCounts_incrementContemptCount` | `Proofs/Contempt.lean` | low |  |
| `sumContemptCounts_incrementContemptCount_gt` | `Proofs/Contempt.lean` | low |  |
| `sumContemptCounts_positive_after_increment` | `Proofs/Contempt.lean` | low |  |
| `terminalClosedAccounted_of_status_closed` | `Proofs/CertificateFacts.lean` |  |  |
| `tool_execution_closing_case_blocks_followup_decisions` | `Proofs/ExecutionConfinement.lean` | high | Shows that a closing execution seals the engine against later decisions. |
| `updateCase_preserves_court_name` | `Proofs/StateNonInterference.lean` | low |  |
| `updateCase_preserves_policy` | `Proofs/StateNonInterference.lean` | low |  |
| `updateCase_preserves_schema_version` | `Proofs/StateNonInterference.lean` | low |  |
| `validRule12Ground_internationalClaw_disables_subject_matter_jurisdiction` | `Proofs/RecentCourtProfiles.lean` | medium | Shows that the International Claw profile removes the federal subject-matter Rule 12 ground. |
| `validateEnterJudgment_bench_hung_error` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_bench_ok` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_bench_ok_implies_bench_opinion` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_bench_ok_implies_no_hung` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_bench_requires_opinion` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_jury_disposition_hung_error` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_jury_disposition_pending_error` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_jury_disposition_verdict_defendant_ok` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_jury_disposition_verdict_plaintiff_ok` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_ok_implies_jury_disposition_allows` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_ok_implies_jury_disposition_is_verdict` | `Proofs/ValidateEnterJudgment.lean` | medium | Shows that judgment entry on a jury case requires an actual verdict rather than a pending or hung state. |
| `validateEnterJudgment_ok_implies_no_hung` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_ok_implies_trial_status` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_ok_jury_implies_not_pending_or_hung` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateEnterJudgment_requires_trial_status` | `Proofs/ValidateEnterJudgment.lean` | low |  |
| `validateRule59Timing_of_isRule59Timely_error` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateRule59Timing_of_isRule59Timely_false` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateRule59Timing_of_isRule59Timely_true` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateRule59Timing_ok_implies_isRule59Timely_true` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateRule60Timing_of_isRule60Timely_error` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateRule60Timing_of_isRule60Timely_false` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateRule60Timing_of_isRule60Timely_true` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateRule60Timing_ok_implies_isRule60Timely_true` | `Proofs/ValidatePostJudgmentMotions.lean` | low |  |
| `validateTrialActionPhase_gate_error` | `Proofs/ValidateTrialActionPhase.lean` | low |  |
| `validateTrialActionPhase_invalid_current_phase` | `Proofs/ValidateTrialActionPhase.lean` | low |  |
| `validateTrialActionPhase_ok` | `Proofs/ValidateTrialActionPhase.lean` | low |  |
| `validateTrialActionPhase_ok_implies_gate_true` | `Proofs/ValidateTrialActionPhase.lean` | low |  |
| `validateTrialActionPhase_ok_implies_phase_parse_success` | `Proofs/ValidateTrialActionPhase.lean` | low |  |
| `voir_dire_opportunities_leave_defendant_question_below_its_disallow_limit_on_sample` | `Proofs/RecentVoirDireLimits.lean` |  |  |
| `voir_dire_opportunities_remove_plaintiff_question_after_disallow_limit_on_sample` | `Proofs/RecentVoirDireLimits.lean` |  |  |
