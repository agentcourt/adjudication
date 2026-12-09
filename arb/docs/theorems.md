# Theorems

This catalog lists source declarations.  The [proof root](../engine/Proofs.lean) determines which modules the `Proofs` build checks.

| Theorem | File | Importance | Comment |
|---|---|---|---|
| `ClosedCertificateFacts.closed_resolution_agrees_with_matched_case` | `Proofs/CertificateFacts.lean` |  |  |
| `ClosedCertificateFacts.decision_rule_facts` | `Proofs/CertificateFacts.lean` |  |  |
| `ClosedCertificateFacts.demonstrated_sound` | `Proofs/CertificateFacts.lean` | medium | Extracts demonstrated-outcome soundness from the closed certificate fact package. |
| `ClosedCertificateFacts.no_majority_sound` | `Proofs/CertificateFacts.lean` | medium | Extracts no-majority soundness from the closed certificate fact package. |
| `ClosedCertificateFacts.not_demonstrated_sound` | `Proofs/CertificateFacts.lean` | medium | Extracts not-demonstrated outcome soundness from the closed certificate fact package. |
| `CountDecisionRuleSpec.eq_currentResolution_of_summary` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `CountDecisionRuleSpec.eq_engineResolution` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `CountDecisionRuleSpec.not_demonstrated_threshold` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `DecisionCounts.engineResolution_flip` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `DecisionCounts.flip_admissible` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `DecisionCounts.not_both_thresholds` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `DecisionCounts.ofDeliberationSummary_admissible` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `DeliberationSummary.afterDemonstratedVote_demonstratedViable_iff` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.afterDemonstratedVote_notDemonstratedViable_implies` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.afterNotDemonstratedVote_demonstratedViable_implies` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.afterNotDemonstratedVote_notDemonstratedViable_iff` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.afterSeatedMemberRemoval_demonstratedViable_implies` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.afterSeatedMemberRemoval_notDemonstratedViable_implies` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.closedResolution_eq_no_majority_of_currentResolution_none` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.closedResolution_eq_no_majority_of_noMajorityClosure` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.closedResolution_eq_of_currentResolution` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.currentResolution_demonstrated_implies_threshold` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `DeliberationSummary.currentResolution_eq_of_closedResolution_ne_no_majority` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.currentResolution_none_implies_below_threshold` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `DeliberationSummary.currentResolution_none_of_noSubstantiveOutcomeViable` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.currentResolution_not_demonstrated_implies_threshold` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `DeliberationSummary.demonstratedViable_of_currentResolution` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.demonstrated_count_lt_required_of_not_viable` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.flipSubstantiveCounts_demonstratedViable_iff` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.flipSubstantiveCounts_noSubstantiveOutcomeViable_iff` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.flipSubstantiveCounts_notDemonstratedViable_iff` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.noMajorityClosure_of_closedResolution_no_majority` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.noMajoritySound_of_noMajorityClosure` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.noMajoritySound_of_noSubstantiveOutcomeViable` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.noSubstantiveOutcomeViable_of_currentResolution_none_of_round_complete` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.notDemonstratedViable_of_currentResolution` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `DeliberationSummary.not_demonstrated_count_lt_required_of_not_viable` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `StepPathMaximal_terminal_accounted` | `Proofs/MaximalRuns.lean` |  |  |
| `addArgument_decreases_remainingMeritsSteps` | `Proofs/BoundedTermination.lean` |  |  |
| `addArgument_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `addClosing_decreases_remainingMeritsSteps` | `Proofs/BoundedTermination.lean` |  |  |
| `addClosing_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `addFiling_phaseRank_mono` | `Proofs/Progress.lean` |  |  |
| `addFiling_preserves_councilMemberIds` | `Proofs/CaseFrame.lean` |  |  |
| `addFiling_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `addFiling_preserves_council_members` | `Proofs/NoStuck.lean` |  |  |
| `addFiling_preserves_council_votes` | `Proofs/NoStuck.lean` |  |  |
| `addFiling_preserves_deliberation_round` | `Proofs/NoStuck.lean` |  |  |
| `addFiling_preserves_offered_evidence` | `Proofs/AggregateLimits.lean` |  |  |
| `addFiling_preserves_proposition` | `Proofs/CaseFrame.lean` |  |  |
| `addFiling_preserves_status` | `Proofs/BoundedTermination.lean` |  |  |
| `addFiling_preserves_submitted_evidence` | `Proofs/BoundedTermination.lean` |  |  |
| `addFiling_preserves_technical_reports` | `Proofs/AggregateLimits.lean` |  |  |
| `addOpening_decreases_remainingMeritsSteps` | `Proofs/BoundedTermination.lean` |  |  |
| `addOpening_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `addRebuttal_decreases_remainingMeritsSteps` | `Proofs/BoundedTermination.lean` |  |  |
| `addRebuttal_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `addSurrebuttal_decreases_remainingMeritsSteps` | `Proofs/BoundedTermination.lean` |  |  |
| `addSurrebuttal_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `advanceAfterMerits_phaseRank_mono` | `Proofs/Progress.lean` |  |  |
| `advanceAfterMerits_preserves_councilMemberIds` | `Proofs/CaseFrame.lean` |  |  |
| `advanceAfterMerits_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `advanceAfterMerits_preserves_council_members` | `Proofs/NoStuck.lean` |  |  |
| `advanceAfterMerits_preserves_council_votes` | `Proofs/NoStuck.lean` |  |  |
| `advanceAfterMerits_preserves_deliberation_round` | `Proofs/NoStuck.lean` |  |  |
| `advanceAfterMerits_preserves_offered_evidence` | `Proofs/AggregateLimits.lean` |  |  |
| `advanceAfterMerits_preserves_proposition` | `Proofs/CaseFrame.lean` |  |  |
| `advanceAfterMerits_preserves_status` | `Proofs/BoundedTermination.lean` |  |  |
| `advanceAfterMerits_preserves_submitted_evidence` | `Proofs/BoundedTermination.lean` |  |  |
| `advanceAfterMerits_preserves_technical_reports` | `Proofs/AggregateLimits.lean` |  |  |
| `advanceDeliberationRound_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `appendCurrentRoundVote_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `appendSubmittedEvidence_preserves_councilMemberIds` | `Proofs/CaseFrame.lean` |  |  |
| `appendSubmittedEvidence_preserves_material_limits` | `Proofs/AggregateLimits.lean` |  |  |
| `appendSubmittedEvidence_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `appendSubmittedEvidence_preserves_proposition` | `Proofs/CaseFrame.lean` |  |  |
| `appendSubmittedEvidence_preserves_status` | `Proofs/BoundedTermination.lean` |  |  |
| `appendSupplementalMaterials_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `appendSupplementalMaterials_preserves_councilMemberIds` | `Proofs/CaseFrame.lean` |  |  |
| `appendSupplementalMaterials_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `appendSupplementalMaterials_preserves_council_members` | `Proofs/NoStuck.lean` |  |  |
| `appendSupplementalMaterials_preserves_council_votes` | `Proofs/NoStuck.lean` |  |  |
| `appendSupplementalMaterials_preserves_deliberation_round` | `Proofs/NoStuck.lean` |  |  |
| `appendSupplementalMaterials_preserves_material_limits` | `Proofs/AggregateLimits.lean` |  |  |
| `appendSupplementalMaterials_preserves_phaseRank` | `Proofs/Progress.lean` |  |  |
| `appendSupplementalMaterials_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `appendSupplementalMaterials_preserves_proposition` | `Proofs/CaseFrame.lean` |  |  |
| `appendSupplementalMaterials_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `appendSupplementalMaterials_preserves_status` | `Proofs/BoundedTermination.lean` |  |  |
| `appendSupplementalMaterials_preserves_submitted_evidence` | `Proofs/BoundedTermination.lean` |  |  |
| `append_preserves_membership_property` | `Proofs/RecordProvenance.lean` |  |  |
| `bilateralComplete_filingCount_eq_one` | `Proofs/DueProcess.lean` |  |  |
| `bilateralComplete_implies_bilateral_parity` | `Proofs/ProcedureShape.lean` |  |  |
| `bilateralStarted_implies_bilateral_parity` | `Proofs/ProcedureShape.lean` |  |  |
| `caseFrameMatches_refl` | `Proofs/Progress.lean` |  |  |
| `caseFrameMatches_trans` | `Proofs/Progress.lean` |  |  |
| `checkReplayCertificate_closed_demonstrated_sound` | `Proofs/CertificateSoundness.lean` | high | Shows that an accepted replay certificate for a closed demonstrated state satisfies the demonstrated vote threshold. |
| `checkReplayCertificate_closed_filing_counts` | `Proofs/CertificateSoundness.lean` |  |  |
| `checkReplayCertificate_closed_merits_complete` | `Proofs/CertificateSoundness.lean` |  |  |
| `checkReplayCertificate_closed_no_majority_sound` | `Proofs/CertificateSoundness.lean` | high | Shows that an accepted replay certificate for a closed no-majority state satisfies the executable no-majority conditions. |
| `checkReplayCertificate_closed_not_demonstrated_sound` | `Proofs/CertificateSoundness.lean` | high | Shows that an accepted replay certificate for a closed not-demonstrated state satisfies the not-demonstrated vote threshold. |
| `checkReplayCertificate_closed_substantive_threshold` | `Proofs/CertificateSoundness.lean` |  |  |
| `checkReplayCertificate_ok_blocked_terminal_accounted` | `Proofs/Replay.lean` |  |  |
| `checkReplayCertificate_ok_decisionSummary_produced` | `Proofs/DecisionSummary.lean` |  |  |
| `checkReplayCertificate_ok_decisionSummary_replayed` | `Proofs/DecisionSummary.lean` |  |  |
| `checkReplayCertificate_ok_iff` | `Proofs/Replay.lean` | high | Shows that certificate acceptance is exact initialized replay to the claimed state. |
| `checkReplayCertificate_ok_length_le_initializedBudget` | `Proofs/Replay.lean` | medium | Bounds the accepted certificate action list by the initialized procedural budget. |
| `checkReplayCertificate_ok_reachable` | `Proofs/Replay.lean` | high | Shows that an accepted replay certificate claims a reachable state. |
| `checkReplayCertificate_ok_stepPath` | `Proofs/Replay.lean` |  |  |
| `checkReplayCertificate_ok_terminal_status_accounted` | `Proofs/Replay.lean` | high | Accounts for accepted replay certificates whose claimed state is closed or failed. |
| `checkReplayCertificate_status_closed_decisionSummary` | `Proofs/DecisionSummary.lean` |  |  |
| `checkReplayCertificate_status_closed_facts` | `Proofs/CertificateFacts.lean` | high | Packages exact replay, reachability, terminal accounting, merits completion, filing counts, outcome soundness, and decision-summary replay for accepted closed certificates. |
| `checkReplayCertificate_status_closed_filing_counts` | `Proofs/CertificateSoundness.lean` |  |  |
| `checkReplayCertificate_status_closed_merits_complete` | `Proofs/CertificateSoundness.lean` |  |  |
| `checkReplayCertificate_status_failed_facts` | `Proofs/CertificateFacts.lean` | high | Packages exact replay, reachability, length bound, failure record, and decision-summary replay for accepted failed certificates. |
| `checkReplayCertificate_terminal_facts` | `Proofs/CertificateFacts.lean` | high | Packages accepted terminal certificates as either closed facts or failed facts. |
| `closeDeliberation_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `concat_length_ge_two_of_isEmpty_false` | `Proofs/BoundedTermination.lean` |  |  |
| `continueDeliberation_after_append_demonstrated_vote_same_round_demonstratedViable_iff` | `Proofs/ViableOutcomes.lean` |  |  |
| `continueDeliberation_after_append_demonstrated_vote_same_round_notDemonstratedViable_implies` | `Proofs/ViableOutcomes.lean` |  |  |
| `continueDeliberation_after_append_demonstrated_vote_same_round_preserves_notDemonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `continueDeliberation_after_append_not_demonstrated_vote_same_round_demonstratedViable_implies` | `Proofs/ViableOutcomes.lean` |  |  |
| `continueDeliberation_after_append_not_demonstrated_vote_same_round_notDemonstratedViable_iff` | `Proofs/ViableOutcomes.lean` |  |  |
| `continueDeliberation_after_append_not_demonstrated_vote_same_round_preserves_demonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `continueDeliberation_closed_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` | high | Shows that a closed `demonstrated` result from deliberation meets the configured vote threshold. |
| `continueDeliberation_closed_implies_summary_closedResolution` | `Proofs/OutcomeSoundness.lean` |  |  |
| `continueDeliberation_closed_no_majority_implies_summary_noMajorityClosure` | `Proofs/OutcomeSoundness.lean` |  |  |
| `continueDeliberation_closed_no_majority_of_summary_noMajorityClosure` | `Proofs/OutcomeSoundness.lean` |  |  |
| `continueDeliberation_closed_no_majority_sound` | `Proofs/OutcomeSoundness.lean` | high | Shows that a closed `no_majority` result occurs only after threshold failure plus one of the two executable closure conditions. |
| `continueDeliberation_closed_not_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` | high | Shows that a closed `not_demonstrated` result from deliberation meets the configured vote threshold. |
| `continueDeliberation_closed_of_summary_closedResolution` | `Proofs/OutcomeSoundness.lean` |  |  |
| `continueDeliberation_closed_resolution_enum` | `Proofs/TerminalStates.lean` |  |  |
| `continueDeliberation_closes_same_resolution_of_currentRoundVotes_perm` | `Proofs/VoteOrder.lean` |  |  |
| `continueDeliberation_deliberation_round_mono` | `Proofs/Progress.lean` |  |  |
| `continueDeliberation_does_not_increase_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `continueDeliberation_extends_materials_for` | `Proofs/RecordProvenance.lean` |  |  |
| `continueDeliberation_live_has_nextCouncilMember` | `Proofs/NoStuck.lean` | high | Shows that a live deliberation transition still leaves a next seated council voter. |
| `continueDeliberation_ok` | `Proofs/Realizability.lean` |  |  |
| `continueDeliberation_phaseRank_mono` | `Proofs/Progress.lean` |  |  |
| `continueDeliberation_phase_closed_implies_status_closed` | `Proofs/NoStuck.lean` |  |  |
| `continueDeliberation_phase_deliberation_or_closed` | `Proofs/NoStuck.lean` |  |  |
| `continueDeliberation_preserves_caseFrame_for` | `Proofs/CaseFrame.lean` | medium | Shows that deliberation can change votes, status, phase, and resolution without changing the case frame. |
| `continueDeliberation_preserves_councilVoteIntegrity_for` | `Proofs/CouncilIntegrity.lean` |  |  |
| `continueDeliberation_preserves_council_members` | `Proofs/CouncilStatus.lean` |  |  |
| `continueDeliberation_preserves_council_votes` | `Proofs/CouncilStatus.lean` |  |  |
| `continueDeliberation_preserves_material_limits` | `Proofs/GlobalInvariants.lean` |  |  |
| `continueDeliberation_preserves_material_limits_for` | `Proofs/StepPreservation.lean` |  |  |
| `continueDeliberation_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `continueDeliberation_preserves_phaseShape_for` | `Proofs/StepPreservation.lean` |  |  |
| `continueDeliberation_preserves_recordProvenance_for` | `Proofs/RecordProvenance.lean` |  |  |
| `continueDeliberation_preserves_terminalStatusInvariant_of_active` | `Proofs/MaximalRuns.lean` |  |  |
| `continueDeliberation_status_ne_failed` | `Proofs/TerminalStates.lean` |  |  |
| `councilMemberIdsCanonicalList_of_ids_eq` | `Proofs/Realizability.lean` |  |  |
| `councilMemberIds_eq_nil_iff` | `Proofs/CouncilIntegrity.lean` |  |  |
| `councilMemberIds_failure_update` | `Proofs/CaseFrame.lean` |  |  |
| `councilMemberIds_status_update` | `Proofs/Reachability.lean` |  |  |
| `councilVoteIntegrity_congr` | `Proofs/CouncilIntegrity.lean` |  |  |
| `countThresholdRule_spec` | `Proofs/DecisionRuleCharacterization.lean` |  |  |
| `currentResolution_demonstrated_implies_deliberationSummary_demonstratedViable` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `currentResolution_demonstrated_implies_sound` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `currentResolution_demonstrated_of_requiredVotes_le` | `Proofs/ThresholdMonotonicity.lean` |  |  |
| `currentResolution_eq_of_currentRoundVotes_perm` | `Proofs/VoteOrder.lean` |  |  |
| `currentResolution_none_implies_below_threshold` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `currentResolution_none_of_requiredVotes_le` | `Proofs/ThresholdMonotonicity.lean` |  |  |
| `currentResolution_not_demonstrated_implies_deliberationSummary_notDemonstratedViable` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `currentResolution_not_demonstrated_implies_sound` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `currentResolution_not_demonstrated_of_requiredVotes_le` | `Proofs/ThresholdMonotonicity.lean` |  |  |
| `currentResolution_some_enum` | `Proofs/TerminalStates.lean` |  |  |
| `currentRoundVoteIdsDistinct_set_votes` | `Proofs/CouncilIntegrity.lean` |  |  |
| `currentRoundVoteIds_length_eq_seatedCouncilMemberIds_length_of_same_members` | `Proofs/CouncilIntegrity.lean` |  |  |
| `currentRoundVoteIds_subset_seatedCouncilMemberIds` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `currentRoundVoteIntegrity_empty` | `Proofs/CouncilIntegrity.lean` |  |  |
| `currentRoundVotesFromSeatedMembers_set_votes` | `Proofs/CouncilIntegrity.lean` |  |  |
| `currentRoundVotes_any_false_of_not_mem` | `Proofs/Realizability.lean` |  |  |
| `currentRoundVotes_empty_after_round_increment` | `Proofs/NoStuck.lean` |  |  |
| `currentRoundVotes_length_lt_seatedCouncilMemberCount_of_fresh_seated` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `decisionSummary_closedResolution_eq_of_currentRoundVotes_perm` | `Proofs/DecisionSummary.lean` |  |  |
| `decisionSummary_eq_of_currentRoundVotes_perm` | `Proofs/DecisionSummary.lean` |  |  |
| `decisionSummary_toDeliberationSummary` | `Proofs/DecisionSummary.lean` |  |  |
| `defendantOptionalSequence_implies_optional_parity` | `Proofs/ProcedureShape.lean` |  |  |
| `deliberationSummaryForCase_closedResolution_eq_of_currentRoundVotes_perm` | `Proofs/VoteOrder.lean` |  |  |
| `deliberationSummaryForCase_closedResolution_no_majority_of_requiredVotes_le` | `Proofs/ThresholdMonotonicity.lean` |  |  |
| `deliberationSummaryForCase_eq_of_currentRoundVotes_perm` | `Proofs/VoteOrder.lean` |  |  |
| `deliberationSummaryForCase_noMajorityClosureReason_of_requiredVotes_le` | `Proofs/ThresholdMonotonicity.lean` |  |  |
| `deliberationSummaryForCase_noMajorityClosure_of_currentResolution_none_of_round_complete` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `deliberationSummaryForCase_noMajorityClosure_of_requiredVotes_le` | `Proofs/ThresholdMonotonicity.lean` |  |  |
| `deliberationSummaryForCase_noMajoritySound_of_currentResolution_none_of_round_complete` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `deliberationSummaryForCase_noSubstantiveOutcomeViable_implies_below_threshold` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `deliberationSummaryForCase_noSubstantiveOutcomeViable_of_currentResolution_none_of_round_complete` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `deliberationSummaryForCase_noSubstantiveOutcomeViable_of_requiredVotes_le` | `Proofs/ThresholdMonotonicity.lean` |  |  |
| `deliberationSummary_after_append_demonstrated_vote` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_append_demonstrated_vote_demonstratedViable_iff_of_fresh_seated` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_append_demonstrated_vote_notDemonstratedViable_implies_of_fresh_seated` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_append_demonstrated_vote_preserves_notDemonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_append_not_demonstrated_vote` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_append_not_demonstrated_vote_demonstratedViable_implies_of_fresh_seated` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_append_not_demonstrated_vote_notDemonstratedViable_iff_of_fresh_seated` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_append_not_demonstrated_vote_preserves_demonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_failed_seated_member_removal` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_failed_seated_member_removal_preserves_noSubstantiveOutcomeViable` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_seated_member_removal` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_seated_member_removal_demonstratedViable_implies_of_fresh_seated` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_seated_member_removal_notDemonstratedViable_implies_of_fresh_seated` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_seated_member_removal_preserves_demonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_after_seated_member_removal_preserves_notDemonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `deliberationSummary_current_round_vote_count_lt_seated_count_of_fresh_seated` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `deliberationSummary_noSubstantiveOutcomeViable_implies_currentResolution_none` | `Proofs/ViableOutcomesCore.lean` |  |  |
| `deliberationSummary_substantive_vote_count_le_current_round_vote_count` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `deliverClosingStatement_success` | `Proofs/Realizability.lean` |  |  |
| `eq_nil_of_not_one_le_length` | `Proofs/BoundedTermination.lean` |  |  |
| `failCase_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `failCase_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `failCouncilMemberOpportunity_result` | `Proofs/StepPreservation.lean` |  |  |
| `failMemberStatus_shrinks_seatedCouncilMemberIds` | `Proofs/CouncilStatus.lean` |  |  |
| `failOpportunity_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `failOpportunity_preserves_caseFrame` | `Proofs/CaseFrame.lean` |  |  |
| `failOpportunity_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `failOpportunity_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `failOpportunity_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `failOpportunity_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `failOpportunity_result` | `Proofs/StepPreservation.lean` |  |  |
| `failOpportunity_same_round_preserves_noSubstantiveOutcomeViable` | `Proofs/ViableOutcomes.lean` |  |  |
| `failUnvotedCouncilMember_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `filed_rebuttal_and_surrebuttal_advance_the_case` | `Proofs/MeritsFlow.lean` |  |  |
| `filingCountForRole_eq_filingCount` | `Proofs/Reachability.lean` |  |  |
| `filingCountForRole_foldl` | `Proofs/Reachability.lean` |  |  |
| `filingCount_append` | `Proofs/Reachability.lean` |  |  |
| `filingCount_nil` | `Proofs/Reachability.lean` |  |  |
| `filingCount_single` | `Proofs/Reachability.lean` |  |  |
| `filter_length_eq_length_of_all_seated` | `Proofs/BoundedTermination.lean` |  |  |
| `fixedFrameProgress_refl` | `Proofs/Progress.lean` |  |  |
| `fixedFrameProgress_trans` | `Proofs/Progress.lean` |  |  |
| `full_split_round_advances_deliberation` | `Proofs/Deliberation.lean` |  |  |
| `getOptionalArray_textPayload_offered` | `Proofs/Realizability.lean` |  |  |
| `getOptionalArray_textPayload_reports` | `Proofs/Realizability.lean` |  |  |
| `getOptionalString_councilVoteJson_rationale` | `Proofs/Realizability.lean` |  |  |
| `getString_councilVoteJson_member` | `Proofs/Realizability.lean` |  |  |
| `getString_councilVoteJson_vote` | `Proofs/Realizability.lean` |  |  |
| `getString_meritsPayload` | `Proofs/Realizability.lean` |  |  |
| `getString_textPayload` | `Proofs/Realizability.lean` |  |  |
| `hasDuplicateStrings_eq_false_of_nodup` | `Proofs/CouncilIntegrity.lean` |  |  |
| `hasDuplicateStrings_eq_true_of_not_nodup` | `Proofs/CouncilIntegrity.lean` |  |  |
| `hasInvalidCouncilMemberIds_false_implies_canonical` | `Proofs/Realizability.lean` |  |  |
| `initializeCase_deterministic` | `Proofs/Replay.lean` |  |  |
| `initializeCase_establishes_caseFrame` | `Proofs/CaseFrame.lean` | high | Successful initialization fixes the proposition, policy, and council member identities. |
| `initializeCase_establishes_councilIdsUnique` | `Proofs/CouncilIntegrity.lean` |  |  |
| `initializeCase_establishes_councilMemberCount_eq_policySize` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `initializeCase_establishes_councilMemberIdsCanonical` | `Proofs/Realizability.lean` |  |  |
| `initializeCase_establishes_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `initializeCase_establishes_materialLimits` | `Proofs/GlobalInvariants.lean` | medium | Shows that initialization starts with no admitted supplemental materials. |
| `initializeCase_establishes_max_deliberation_rounds_positive` | `Proofs/BoundedTermination.lean` |  |  |
| `initializeCase_establishes_nonempty_council` | `Proofs/CouncilIntegrity.lean` |  |  |
| `initializeCase_establishes_phaseShape` | `Proofs/GlobalInvariants.lean` | medium | Shows that initialization starts in the intended opening-state structure. |
| `initializeCase_establishes_pristineCouncilState` | `Proofs/NoStuck.lean` | medium | Shows that deliberation starts from a clean council record: no votes, round one, and every member seated. |
| `initializeCase_establishes_recordProvenance` | `Proofs/RecordProvenance.lean` | medium | Successful initialization starts with an empty admitted-material record, so provenance holds immediately. |
| `initializeCase_establishes_required_votes_positive` | `Proofs/NoStuck.lean` |  |  |
| `initializeCase_establishes_textLimitsPositive` | `Proofs/Realizability.lean` |  |  |
| `initializeCase_no_invalid_councilMemberIds` | `Proofs/Realizability.lean` |  |  |
| `initializeCase_phase_openings` | `Proofs/OutcomeSoundness.lean` | medium | Shows that successful initialization cannot already produce a closed case. |
| `initializeCase_rejects_duplicate_member_ids` | `Proofs/InitializeCase.lean` | medium | Shows that initialization rejects duplicate council member identifiers. |
| `initializeCase_rejects_empty_member_id` | `Proofs/InitializeCase.lean` |  |  |
| `initializeCase_rejects_untrimmed_member_id` | `Proofs/InitializeCase.lean` |  |  |
| `initializeCase_remainingStepBudget` | `Proofs/BoundedTermination.lean` | medium | Computes the explicit initial budget of a successfully initialized case. |
| `initializeCase_requires_matching_council_size` | `Proofs/InitializeCase.lean` |  |  |
| `initializeCase_reseats_every_council_member` | `Proofs/InitializeCase.lean` |  |  |
| `initializeCase_sets_core_case_fields` | `Proofs/InitializeCase.lean` |  |  |
| `initializeCase_status_active` | `Proofs/BoundedTermination.lean` |  |  |
| `initializeCase_validates_policy` | `Proofs/Realizability.lean` |  |  |
| `initializedStepPathMaximal_terminal_accounted` | `Proofs/MaximalRuns.lean` |  |  |
| `initialized_run_preserves_caseFrame` | `Proofs/CaseFrame.lean` | high | Lifts the case-frame invariant from individual steps to whole runs that begin at successful initialization. |
| `initialized_run_progresses_in_initial_frame` | `Proofs/Progress.lean` |  |  |
| `list_length_eq_of_nodup_same_members` | `Proofs/CouncilIntegrity.lean` |  |  |
| `list_length_le_of_nodup_subset` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `list_length_lt_of_nodup_subset_and_fresh` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `materialOriginAllowed_of_arguments` | `Proofs/RecordProvenance.lean` |  |  |
| `materialOriginAllowed_of_rebuttals` | `Proofs/RecordProvenance.lean` |  |  |
| `materialOriginAllowed_of_surrebuttals` | `Proofs/RecordProvenance.lean` |  |  |
| `materialsExtend_refl` | `Proofs/RecordProvenance.lean` |  |  |
| `materialsExtend_trans` | `Proofs/RecordProvenance.lean` | medium | Append-only record growth composes across successful runs. |
| `maximalStepPath_status_terminal` | `Proofs/MaximalRuns.lean` |  |  |
| `maximalStepPath_terminal_accounted` | `Proofs/MaximalRuns.lean` |  |  |
| `mem_concat_last_of_not_mem_prefix` | `Proofs/CouncilStatus.lean` |  |  |
| `ne_nil_of_one_le_length` | `Proofs/BoundedTermination.lean` |  |  |
| `newCouncilVotesComeFromSeated_of_same_votes` | `Proofs/CouncilStatus.lean` |  |  |
| `nextCouncilMember_none_implies_round_complete` | `Proofs/CouncilIntegrity.lean` |  |  |
| `nextCouncilMember_some_implies_deliberationSummary_round_capacity` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `nextCouncilMember_some_implies_seated_and_fresh` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `nextCouncilMember_some_of_empty_currentRoundVotes` | `Proofs/NoStuck.lean` |  |  |
| `nextCouncilMember_some_of_incomplete_round` | `Proofs/NoStuck.lean` |  |  |
| `nextOpportunityForPhase_closes_rebuttals_after_one_turn` | `Proofs/ProcedureShape.lean` |  |  |
| `nextOpportunityForPhase_closes_surrebuttals_after_one_turn` | `Proofs/ProcedureShape.lean` |  |  |
| `nextOpportunityForPhase_offers_rebuttal_only_to_plaintiff` | `Proofs/ProcedureShape.lean` |  |  |
| `nextOpportunityForPhase_offers_surrebuttal_only_to_defendant` | `Proofs/ProcedureShape.lean` |  |  |
| `nextOpportunity_allows_deliver_closing_statement` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_allows_pass_phase_opportunity` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_allows_record_opening_statement` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_allows_submit_argument` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_allows_submit_council_vote` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_allows_submit_evidence` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_allows_submit_rebuttal` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_allows_submit_surrebuttal` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_phase_eq` | `Proofs/StepPreservation.lean` |  |  |
| `nextOpportunity_role_arguments` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_role_closings` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_role_deliberation` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_role_openings` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_role_rebuttals` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_role_surrebuttals` | `Proofs/OpportunityAgreement.lean` |  |  |
| `nextOpportunity_skips_voted_and_nonseated_members` | `Proofs/Deliberation.lean` |  |  |
| `nextOpportunity_starts_with_plaintiff_opening` | `Proofs/MeritsFlow.lean` |  |  |
| `offeredCount_append` | `Proofs/Reachability.lean` |  |  |
| `offeredCount_eq_length_of_all_role` | `Proofs/AggregateLimits.lean` |  |  |
| `offeredCount_nil` | `Proofs/Reachability.lean` |  |  |
| `offeredCount_zero_of_all_other_role` | `Proofs/AggregateLimits.lean` |  |  |
| `offeredEvidenceCountForRole_eq_offeredCount` | `Proofs/Reachability.lean` |  |  |
| `offeredEvidenceCountForRole_foldl` | `Proofs/Reachability.lean` |  |  |
| `parseOfferedEvidenceEntries_all_phase` | `Proofs/RecordProvenance.lean` |  |  |
| `parseOfferedEvidenceEntries_all_role` | `Proofs/StepPreservation.lean` |  |  |
| `parseOfferedEvidenceEntry_phase` | `Proofs/RecordProvenance.lean` |  |  |
| `parseOfferedEvidenceEntry_role` | `Proofs/StepPreservation.lean` |  |  |
| `parseOfferedEvidence_all_phase` | `Proofs/RecordProvenance.lean` |  |  |
| `parseOfferedEvidence_all_role` | `Proofs/StepPreservation.lean` |  |  |
| `parseOfferedEvidence_meritsPayload` | `Proofs/Realizability.lean` |  |  |
| `parseTechnicalReportEntries_all_phase` | `Proofs/RecordProvenance.lean` |  |  |
| `parseTechnicalReportEntries_all_role` | `Proofs/StepPreservation.lean` |  |  |
| `parseTechnicalReportEntry_phase` | `Proofs/RecordProvenance.lean` |  |  |
| `parseTechnicalReportEntry_role` | `Proofs/StepPreservation.lean` |  |  |
| `parseTechnicalReports_all_phase` | `Proofs/RecordProvenance.lean` |  |  |
| `parseTechnicalReports_all_role` | `Proofs/StepPreservation.lean` |  |  |
| `parseTechnicalReports_meritsPayload` | `Proofs/Realizability.lean` |  |  |
| `passRebuttal_decreases_remainingMeritsSteps` | `Proofs/BoundedTermination.lean` |  |  |
| `passRebuttal_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `passRebuttal_success` | `Proofs/Realizability.lean` |  |  |
| `passSurrebuttal_decreases_remainingMeritsSteps` | `Proofs/BoundedTermination.lean` |  |  |
| `passSurrebuttal_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `passSurrebuttal_success` | `Proofs/Realizability.lean` |  |  |
| `pass_actions_advance_optional_merits_phases` | `Proofs/MeritsFlow.lean` |  |  |
| `phaseShape_closed_merits_complete` | `Proofs/DueProcess.lean` |  |  |
| `phaseShape_implies_proceduralParity` | `Proofs/ProcedureShape.lean` | high | Turns the structural phase invariant into a simpler fairness summary. |
| `plaintiffOptionalSequence_implies_optional_parity` | `Proofs/ProcedureShape.lean` |  |  |
| `plaintiffThenDefendant_some_eq_if_isEmpty` | `Proofs/OpportunityAgreement.lean` |  |  |
| `plaintiffThenDefendant_some_of_bilateralStarted` | `Proofs/NoStuck.lean` |  |  |
| `pristineCouncilState_congr` | `Proofs/NoStuck.lean` |  |  |
| `reachable_active_has_nextOpportunity` | `Proofs/NoStuck.lean` |  |  |
| `reachable_active_has_successful_step` | `Proofs/Realizability.lean` |  |  |
| `reachable_actor_step_allowed_by_nextOpportunity` | `Proofs/OpportunityAgreement.lean` |  |  |
| `reachable_actor_step_matches_nextOpportunity` | `Proofs/OpportunityAgreement.lean` |  |  |
| `reachable_actor_step_role_matches_nextOpportunity` | `Proofs/OpportunityAgreement.lean` |  |  |
| `reachable_closed_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` | high | Lifts demonstrated-outcome soundness to every reachable closed state. |
| `reachable_closed_filing_counts` | `Proofs/DueProcess.lean` |  |  |
| `reachable_closed_merits_complete` | `Proofs/DueProcess.lean` |  |  |
| `reachable_closed_no_majority_sound` | `Proofs/OutcomeSoundness.lean` | high | Lifts no-majority soundness to every reachable closed state. |
| `reachable_closed_not_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` | high | Lifts not-demonstrated outcome soundness to every reachable closed state. |
| `reachable_closed_resolution_enum` | `Proofs/TerminalStates.lean` |  |  |
| `reachable_councilIdsUnique` | `Proofs/CouncilIntegrity.lean` | high | Shows that every reachable state preserves unique council member identifiers. |
| `reachable_councilMemberCount_eq_policySize` | `Proofs/DeliberationSummaryCore.lean` | medium | Shows that every reachable state preserves the initialized council size. |
| `reachable_councilMemberIdsCanonical` | `Proofs/Realizability.lean` |  |  |
| `reachable_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` | high | Shows that every reachable state preserves distinct current-round votes from seated members and keeps vote rounds bounded. |
| `reachable_currentResolution_is_neutral_under_vote_flip` | `Proofs/Neutrality.lean` | high | Shows that flipping every current-round substantive vote flips the resolution the same way in every reachable state. |
| `reachable_decisionRuleFacts` | `Proofs/DecisionRuleFacts.lean` |  |  |
| `reachable_deliberationSummary_required_votes_positive` | `Proofs/DeliberationSummary.lean` |  |  |
| `reachable_deliberationSummary_seated_count_le_council_size` | `Proofs/DeliberationSummary.lean` |  |  |
| `reachable_deliberationSummary_vote_count_le_seated_count` | `Proofs/DeliberationSummary.lean` |  |  |
| `reachable_deliberation_has_nextCouncilMember` | `Proofs/NoStuck.lean` | high | Shows that every reachable live deliberation state still has a next council voter. |
| `reachable_failed_has_failure` | `Proofs/TerminalStates.lean` |  |  |
| `reachable_live_deliberation_deliberationSummary_has_round_capacity` | `Proofs/NoStuck.lean` |  |  |
| `reachable_materialLimitsRespected` | `Proofs/ReachableMaterialLimits.lean` | high | Shows that cumulative exhibit and report caps hold in every reachable state. |
| `reachable_meritsPhase_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `reachable_nonempty_council` | `Proofs/CouncilIntegrity.lean` | medium | Shows that successful initialization and later steps preserve a nonempty council roster. |
| `reachable_phaseShape` | `Proofs/ReachableInvariants.lean` | high | Shows that every successful public execution preserves the merits sequence. |
| `reachable_phase_closed_implies_status_closed` | `Proofs/NoStuck.lean` | medium | Shows that the phase and status views of closure stay aligned in every reachable state. |
| `reachable_proceduralParity` | `Proofs/ReachableInvariants.lean` | high | Derives side-to-side filing parity for every reachable state. |
| `reachable_recordProvenance` | `Proofs/RecordProvenance.lean` | high | Every reachable state preserves the allowed phase-role origins of admitted materials. |
| `reachable_required_votes_positive` | `Proofs/NoStuck.lean` |  |  |
| `reachable_seatedCouncilMemberCount_le_councilSize` | `Proofs/DeliberationSummaryCore.lean` | medium | Shows that seated council membership never exceeds the initialized council size. |
| `reachable_status_closed_implies_phase_closed` | `Proofs/MaximalRuns.lean` |  |  |
| `reachable_terminalStatusInvariant` | `Proofs/MaximalRuns.lean` |  |  |
| `reachable_textLimitsPositive` | `Proofs/Realizability.lean` |  |  |
| `recordMeritsSubmission_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `recordMeritsSubmission_source_phase` | `Proofs/OpportunityAgreement.lean` |  |  |
| `recordMeritsSubmission_with_materials_details` | `Proofs/StepPreservation.lean` |  |  |
| `recordMeritsSubmission_with_materials_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `recordMeritsSubmission_with_materials_result` | `Proofs/StepPreservation.lean` |  |  |
| `recordMeritsSubmission_without_materials_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `recordMeritsSubmission_without_materials_result` | `Proofs/StepPreservation.lean` |  |  |
| `recordOpeningStatement_success` | `Proofs/Realizability.lean` |  |  |
| `remainingDeliberationSteps_addFiling` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingDeliberationSteps_appendCurrentRoundVote` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingDeliberationSteps_appendSubmittedEvidence` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingDeliberationSteps_appendSupplementalMaterials` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingDeliberationSteps_failUnvotedCouncilMember` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingDeliberationSteps_phase_update` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingDeliberationSteps_removeUnvotedCouncilMember` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingStepBudget_of_phase_ne_closed` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingStepBudget_pos_of_reachable_nonclosed_nondeliberation` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingSubmittedEvidenceSteps_addFiling` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingSubmittedEvidenceSteps_appendSubmittedEvidence_decreases` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingSubmittedEvidenceSteps_appendSupplementalMaterials_addFiling` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingSubmittedEvidenceSteps_phase_update` | `Proofs/BoundedTermination.lean` |  |  |
| `remainingSubmittedEvidenceSteps_stateWithCase_of_submitted_evidence_eq` | `Proofs/BoundedTermination.lean` |  |  |
| `removal_of_current_round_voter_is_rejected` | `Proofs/Deliberation.lean` | medium | Shows that deliberation rejects removal of a member who already voted in the current round. |
| `removal_that_breaks_the_threshold_keeps_deliberation_open` | `Proofs/Deliberation.lean` |  |  |
| `removeUnvotedCouncilMember_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `replayInitialized_blocked_terminal_accounted` | `Proofs/Replay.lean` |  |  |
| `replayInitialized_length_le_initializedBudget` | `Proofs/Replay.lean` |  |  |
| `replayInitialized_success_components` | `Proofs/Replay.lean` |  |  |
| `replayInitialized_success_reachable` | `Proofs/Replay.lean` |  |  |
| `replayInitialized_success_stepPath` | `Proofs/Replay.lean` |  |  |
| `replayInitialized_terminal_status_accounted` | `Proofs/Replay.lean` |  |  |
| `replaySteps_concat_ok` | `Proofs/Replay.lean` |  |  |
| `replaySteps_length_le_initializedBudget` | `Proofs/Replay.lean` |  |  |
| `replaySteps_success_reachable` | `Proofs/Replay.lean` |  |  |
| `replaySteps_success_stepPath` | `Proofs/Replay.lean` |  |  |
| `replaySteps_success_stepPath_of_base` | `Proofs/Replay.lean` |  |  |
| `replaySteps_success_stepReachableFrom` | `Proofs/Replay.lean` |  |  |
| `replaySteps_success_stepReachableFrom_of_base` | `Proofs/Replay.lean` |  |  |
| `reportCount_append` | `Proofs/Reachability.lean` |  |  |
| `reportCount_eq_length_of_all_role` | `Proofs/AggregateLimits.lean` |  |  |
| `reportCount_nil` | `Proofs/Reachability.lean` |  |  |
| `reportCount_zero_of_all_other_role` | `Proofs/AggregateLimits.lean` |  |  |
| `requireCountWithinLimit_ok_implies_le` | `Proofs/StepPreservation.lean` |  |  |
| `requireRole_council` | `Proofs/Realizability.lean` |  |  |
| `requireRole_ok_implies_trim` | `Proofs/OpportunityAgreement.lean` |  |  |
| `requireRole_selectedParty` | `Proofs/Realizability.lean` |  |  |
| `requireRole_selectedPartyProp` | `Proofs/Realizability.lean` |  |  |
| `requireRole_self_of_trim` | `Proofs/Realizability.lean` |  |  |
| `requireTextWithinLimit_x` | `Proofs/Realizability.lean` |  |  |
| `sameRoundDeliberationProgress_blocks_substantive_currentResolution` | `Proofs/ProgressViability.lean` | medium | Shows that same-round deliberation progress cannot create a current substantive resolution after both substantive outcomes are impossible. |
| `sameRoundDeliberationProgress_forces_closedResolution_no_majority` | `Proofs/ProgressViability.lean` |  |  |
| `sameRoundDeliberationProgress_forces_continueDeliberation_closed_no_majority` | `Proofs/ProgressViability.lean` |  |  |
| `sameRoundDeliberationProgress_forces_noMajorityClosure` | `Proofs/ProgressViability.lean` |  |  |
| `sameRoundDeliberationProgress_preserves_noMajorityClosureReason_of_round_complete` | `Proofs/ProgressViability.lean` |  |  |
| `sameRoundDeliberationProgress_preserves_noSubstantiveOutcomeViable` | `Proofs/ProgressViability.lean` |  |  |
| `sameRoundDeliberationProgress_refl` | `Proofs/ProgressViability.lean` |  |  |
| `sameRoundDeliberationProgress_trans` | `Proofs/ProgressViability.lean` |  |  |
| `seatedCouncilMemberCount_eq_length_of_all_seated` | `Proofs/BoundedTermination.lean` |  |  |
| `seatedCouncilMemberCount_failUnvotedCouncilMember` | `Proofs/BoundedTermination.lean` |  |  |
| `seatedCouncilMemberCount_le_memberCount` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `seatedCouncilMemberCount_removeUnvotedCouncilMember` | `Proofs/BoundedTermination.lean` |  |  |
| `seatedCouncilMemberIdsShrink_of_same_members` | `Proofs/CouncilStatus.lean` |  |  |
| `seatedCouncilMemberIdsShrink_refl` | `Proofs/CouncilStatus.lean` |  |  |
| `seatedCouncilMemberIdsShrink_trans` | `Proofs/CouncilStatus.lean` |  |  |
| `seatedCouncilMemberIds_nodup` | `Proofs/CouncilIntegrity.lean` |  |  |
| `seatedCouncilMemberIds_sublist_councilMemberIds` | `Proofs/CouncilIntegrity.lean` |  |  |
| `seatedCouncilMembers_nonempty_of_count_positive` | `Proofs/NoStuck.lean` |  |  |
| `seatedCouncilMembers_nonempty_of_pristine` | `Proofs/NoStuck.lean` |  |  |
| `seatedCount_failure_update_absent` | `Proofs/BoundedTermination.lean` |  |  |
| `seatedCount_status_update_absent` | `Proofs/BoundedTermination.lean` |  |  |
| `seatedFilterLength_failOne` | `Proofs/BoundedTermination.lean` |  |  |
| `seatedFilterLength_removeOne` | `Proofs/BoundedTermination.lean` |  |  |
| `second_argument_advances_to_rebuttals` | `Proofs/MeritsFlow.lean` |  |  |
| `second_closing_opens_deliberation` | `Proofs/MeritsFlow.lean` |  |  |
| `second_demonstrated_vote_keeps_deliberation_open` | `Proofs/Deliberation.lean` |  |  |
| `second_opening_advances_to_arguments` | `Proofs/MeritsFlow.lean` |  |  |
| `selectedPartyRole_trim` | `Proofs/Realizability.lean` |  |  |
| `setCouncilMembers_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `setCouncilVotes_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `setMemberStatus_shrinks_seatedCouncilMemberIds` | `Proofs/CouncilStatus.lean` |  |  |
| `stateWithCase_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `stateWithCase_preserves_caseFrame` | `Proofs/CaseFrame.lean` |  |  |
| `stateWithCase_preserves_material_limits` | `Proofs/AggregateLimits.lean` |  |  |
| `stateWithCase_preserves_phaseShape` | `Proofs/GlobalInvariants.lean` |  |  |
| `stateWithCase_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `stepCore_ok_of_step_ok` | `Proofs/Reachability.lean` |  |  |
| `stepPath_length_le_initializedBudget` | `Proofs/BoundedTermination.lean` | high | Bounds the length of any successful public run from initialization by the initialized step budget. |
| `stepPath_length_plus_budget_le` | `Proofs/BoundedTermination.lean` | medium | Relates any successful public step path to the remaining-step budget of its start state. |
| `stepPath_reachable` | `Proofs/BoundedTermination.lean` |  |  |
| `stepPath_replaySteps_exists` | `Proofs/Replay.lean` |  |  |
| `stepReachableFrom_fixedFrameProgress` | `Proofs/Progress.lean` |  |  |
| `stepReachableFrom_materialsExtend` | `Proofs/RecordProvenance.lean` | high | Any successful public run changes admitted materials only by appending suffixes. |
| `stepReachableFrom_nonseated_stays_nonseated` | `Proofs/CouncilStatus.lean` | high | Once a member is non-seated, later successful public steps do not restore that member to seated. |
| `stepReachableFrom_reachable` | `Proofs/Replay.lean` |  |  |
| `stepReachableFrom_replaySteps_exists` | `Proofs/Replay.lean` |  |  |
| `stepReachableFrom_shrinks_seatedCouncilMemberIds` | `Proofs/CouncilStatus.lean` | high | Along any successful public run, the seated council roster can only shrink. |
| `step_closed_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` | medium | Reduces any closed demonstrated result at the public step boundary to the deliberation closure proof. |
| `step_closed_no_majority_sound` | `Proofs/OutcomeSoundness.lean` | medium | Reduces any closed no-majority result at the public step boundary to the deliberation closure proof. |
| `step_closed_not_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` | medium | Reduces any closed not-demonstrated result at the public step boundary to the deliberation closure proof. |
| `step_closed_resolution_enum` | `Proofs/TerminalStates.lean` |  |  |
| `step_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` | high | Shows that every successful public step decreases the remaining-step budget. |
| `step_deliberation_round_mono` | `Proofs/Progress.lean` |  |  |
| `step_deliver_closing_statement_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_deliver_closing_statement_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_deliver_closing_statement_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_deliver_closing_statement_phase_ne_closed` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_deliver_closing_statement_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_deliver_closing_statement_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_deliver_closing_statement_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_deliver_closing_statement_preserves_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `step_deliver_closing_statement_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_deliver_closing_statement_result` | `Proofs/StepPreservation.lean` |  |  |
| `step_deliver_closing_statement_source_phase` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_deterministic` | `Proofs/Replay.lean` |  |  |
| `step_establishes_fixedFrameProgress` | `Proofs/Progress.lean` |  |  |
| `step_extends_materials` | `Proofs/RecordProvenance.lean` | medium | Every successful public step leaves prior admitted materials intact and may append new ones. |
| `step_fail_opportunity_closed_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_fail_opportunity_closed_no_majority_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_fail_opportunity_closed_not_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_fail_opportunity_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_fail_opportunity_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_fail_opportunity_preserves_caseFrame` | `Proofs/CaseFrame.lean` |  |  |
| `step_fail_opportunity_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_fail_opportunity_preserves_council_votes` | `Proofs/ProgressViability.lean` | medium | Shows that a successful fail-opportunity step preserves the stored council vote list. |
| `step_fail_opportunity_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_fail_opportunity_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_fail_opportunity_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_fail_opportunity_result` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_fail_opportunity_same_round_progress_and_preserves_noSubstantiveOutcomeViable` | `Proofs/ProgressViability.lean` |  |  |
| `step_fail_opportunity_same_round_resilience` | `Proofs/ProgressViability.lean` | high | Packages same-round failure progress, council-vote preservation, no-substantive-outcome preservation, and the blocked substantive current resolution. |
| `step_failed_has_failure` | `Proofs/TerminalStates.lean` |  |  |
| `step_introduces_newCouncilVotes_only_from_seated` | `Proofs/CouncilStatus.lean` | high | Any newly introduced council vote comes from a member seated in the source state. |
| `step_ok_source_status_ne_closed` | `Proofs/MaximalRuns.lean` |  |  |
| `step_ok_source_status_ne_failed` | `Proofs/BoundedTermination.lean` |  |  |
| `step_pass_phase_opportunity_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_pass_phase_opportunity_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_pass_phase_opportunity_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_pass_phase_opportunity_phase_ne_closed` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_pass_phase_opportunity_phase_ne_deliberation` | `Proofs/NoStuck.lean` |  |  |
| `step_pass_phase_opportunity_preserves_caseFrame` | `Proofs/CaseFrame.lean` |  |  |
| `step_pass_phase_opportunity_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_pass_phase_opportunity_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_pass_phase_opportunity_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_pass_phase_opportunity_preserves_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `step_pass_phase_opportunity_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_pass_phase_opportunity_result` | `Proofs/Progress.lean` |  |  |
| `step_phaseRank_mono` | `Proofs/Progress.lean` |  |  |
| `step_preserves_caseFrame` | `Proofs/CaseFrame.lean` | high | Every successful public step preserves the initialized case frame. |
| `step_preserves_councilIdsUnique` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_preserves_councilMemberCount_eq_policySize` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `step_preserves_councilMemberIdsCanonical` | `Proofs/Realizability.lean` |  |  |
| `step_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_preserves_nonempty_council` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` | medium | Every successful public step preserves the allowed origins of admitted materials. |
| `step_preserves_required_votes_positive` | `Proofs/NoStuck.lean` |  |  |
| `step_preserves_terminalStatusInvariant` | `Proofs/MaximalRuns.lean` |  |  |
| `step_preserves_textLimitsPositive` | `Proofs/Realizability.lean` |  |  |
| `step_record_opening_statement_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_record_opening_statement_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_record_opening_statement_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_record_opening_statement_phase_ne_closed` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_record_opening_statement_phase_ne_deliberation` | `Proofs/NoStuck.lean` |  |  |
| `step_record_opening_statement_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_record_opening_statement_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_record_opening_statement_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_record_opening_statement_preserves_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `step_record_opening_statement_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_record_opening_statement_result` | `Proofs/StepPreservation.lean` |  |  |
| `step_record_opening_statement_source_phase` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_remove_council_member_closed_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_remove_council_member_closed_no_majority_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_remove_council_member_closed_not_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_remove_council_member_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_remove_council_member_details` | `Proofs/StepPreservation.lean` |  |  |
| `step_remove_council_member_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_remove_council_member_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_remove_council_member_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_remove_council_member_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_remove_council_member_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_remove_council_member_result` | `Proofs/StepPreservation.lean` | medium | Exposes the timed-out-member removal transition at the public step boundary. |
| `step_remove_council_member_same_round_demonstratedViable_implies` | `Proofs/ViableOutcomes.lean` |  |  |
| `step_remove_council_member_same_round_establishes_sameRoundDeliberationProgress` | `Proofs/ProgressViability.lean` |  |  |
| `step_remove_council_member_same_round_establishes_viableOutcomesShrink` | `Proofs/ProgressViability.lean` |  |  |
| `step_remove_council_member_same_round_forces_continueDeliberation_closed_no_majority` | `Proofs/ProgressViability.lean` |  |  |
| `step_remove_council_member_same_round_notDemonstratedViable_implies` | `Proofs/ViableOutcomes.lean` |  |  |
| `step_remove_council_member_same_round_preserves_demonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `step_remove_council_member_same_round_preserves_noSubstantiveOutcomeViable` | `Proofs/ViableOutcomes.lean` |  |  |
| `step_remove_council_member_same_round_preserves_notDemonstrated_impossibility` | `Proofs/ViableOutcomes.lean` |  |  |
| `step_remove_council_member_same_round_progress_and_preserves_noSubstantiveOutcomeViable` | `Proofs/ProgressViability.lean` |  |  |
| `step_shrinks_seatedCouncilMemberIds` | `Proofs/CouncilStatus.lean` | medium | Every successful public step leaves the seated roster unchanged or removes seated members. |
| `step_strictly_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` | high | Strengthens the budget theorem to a strict decrease at every successful public step. |
| `step_submit_argument_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_submit_argument_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_submit_argument_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_argument_phase_ne_closed` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_submit_argument_phase_ne_deliberation` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_argument_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_submit_argument_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_argument_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_argument_preserves_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_argument_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_argument_source_phase` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_submit_council_vote_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_submit_council_vote_closed_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_submit_council_vote_closed_no_majority_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_submit_council_vote_closed_not_demonstrated_sound` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_submit_council_vote_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_submit_council_vote_details` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_council_vote_details_with_valid_vote` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_council_vote_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_council_vote_introduces_only_seated_currentRoundVote` | `Proofs/CouncilStatus.lean` | medium | Reduces the general new-vote theorem to the single council-vote action. |
| `step_submit_council_vote_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_submit_council_vote_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_council_vote_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_council_vote_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_council_vote_result` | `Proofs/StepPreservation.lean` | medium | Exposes the council-vote transition at the public step boundary. |
| `step_submit_council_vote_same_round_establishes_sameRoundDeliberationProgress` | `Proofs/ProgressViability.lean` |  |  |
| `step_submit_council_vote_same_round_establishes_viableOutcomesShrink` | `Proofs/ProgressViability.lean` |  |  |
| `step_submit_council_vote_same_round_forces_continueDeliberation_closed_no_majority` | `Proofs/ProgressViability.lean` |  |  |
| `step_submit_council_vote_same_round_preserves_noSubstantiveOutcomeViable` | `Proofs/ProgressViability.lean` |  |  |
| `step_submit_council_vote_same_round_progress_and_transport` | `Proofs/ProgressViability.lean` |  |  |
| `step_submit_council_vote_same_round_supports_submitted_outcome` | `Proofs/ViableOutcomes.lean` |  |  |
| `step_submit_evidence_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_submit_evidence_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_evidence_phase_eq_source` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_evidence_phase_ne_closed` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_submit_evidence_phase_ne_deliberation` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_evidence_preserves_caseFrame` | `Proofs/CaseFrame.lean` |  |  |
| `step_submit_evidence_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_submit_evidence_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_evidence_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_evidence_preserves_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_evidence_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_rebuttal_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_submit_rebuttal_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_submit_rebuttal_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_rebuttal_phase_ne_closed` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_submit_rebuttal_phase_ne_deliberation` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_rebuttal_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_submit_rebuttal_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_rebuttal_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_rebuttal_preserves_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_rebuttal_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_rebuttal_source_phase` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_submit_surrebuttal_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `step_submit_surrebuttal_decreases_remainingStepBudget` | `Proofs/BoundedTermination.lean` |  |  |
| `step_submit_surrebuttal_extends_materials` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_surrebuttal_phase_ne_closed` | `Proofs/OutcomeSoundness.lean` |  |  |
| `step_submit_surrebuttal_phase_ne_deliberation` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_surrebuttal_preserves_councilVoteIntegrity` | `Proofs/CouncilIntegrity.lean` |  |  |
| `step_submit_surrebuttal_preserves_material_limits` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_surrebuttal_preserves_phaseShape` | `Proofs/StepPreservation.lean` |  |  |
| `step_submit_surrebuttal_preserves_pristineCouncilState` | `Proofs/NoStuck.lean` |  |  |
| `step_submit_surrebuttal_preserves_recordProvenance` | `Proofs/RecordProvenance.lean` |  |  |
| `step_submit_surrebuttal_source_phase` | `Proofs/OpportunityAgreement.lean` |  |  |
| `submitArgument_success` | `Proofs/Realizability.lean` |  |  |
| `submitCouncilVote_success` | `Proofs/Realizability.lean` |  |  |
| `submitEvidence_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `submitEvidence_budget_result` | `Proofs/BoundedTermination.lean` |  |  |
| `submitEvidence_core_actor_role` | `Proofs/OpportunityAgreement.lean` |  |  |
| `submitEvidence_result` | `Proofs/StepPreservation.lean` |  |  |
| `submitEvidence_source_meritsPhase` | `Proofs/NoStuck.lean` |  |  |
| `submitEvidence_source_phase` | `Proofs/OpportunityAgreement.lean` |  |  |
| `submittedEvidenceCountForRole_append_singleton_different` | `Proofs/BoundedTermination.lean` |  |  |
| `submittedEvidenceCountForRole_append_singleton_same` | `Proofs/BoundedTermination.lean` |  |  |
| `submittedEvidenceCountForRole_concat_different` | `Proofs/BoundedTermination.lean` |  |  |
| `submittedEvidenceCountForRole_concat_same` | `Proofs/BoundedTermination.lean` |  |  |
| `substantive_vote_counts_le_length` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `technicalReportCountForRole_eq_reportCount` | `Proofs/Reachability.lean` |  |  |
| `technicalReportCountForRole_foldl` | `Proofs/Reachability.lean` |  |  |
| `third_demonstrated_vote_closes_the_case` | `Proofs/Deliberation.lean` |  |  |
| `trimString_council` | `Proofs/Realizability.lean` |  |  |
| `trimString_defendant` | `Proofs/Realizability.lean` |  |  |
| `trimString_demonstrated` | `Proofs/Realizability.lean` |  |  |
| `trimString_empty` | `Proofs/Realizability.lean` |  |  |
| `trimString_plaintiff` | `Proofs/Realizability.lean` |  |  |
| `trimString_x` | `Proofs/Realizability.lean` |  |  |
| `validatePolicy_ok_implies_max_deliberation_rounds_positive` | `Proofs/BoundedTermination.lean` |  |  |
| `validatePolicy_ok_implies_required_votes_positive` | `Proofs/NoStuck.lean` |  |  |
| `validatePolicy_ok_implies_textLimitsPositive` | `Proofs/Realizability.lean` |  |  |
| `validatePolicy_rejects_non_strict_majority_threshold` | `Proofs/InitializeCase.lean` | medium | Shows that policy validation rejects thresholds that are not strict majorities. |
| `validatePolicy_rejects_threshold_above_council_size` | `Proofs/InitializeCase.lean` |  |  |
| `viableOutcomesShrink_preserves_noSubstantiveOutcomeViable` | `Proofs/ProgressViability.lean` |  |  |
| `viableOutcomesShrink_refl` | `Proofs/ProgressViability.lean` |  |  |
| `viableOutcomesShrink_trans` | `Proofs/ProgressViability.lean` |  |  |
| `voteCountFor_cons` | `Proofs/DeliberationSummaryCore.lean` |  |  |
| `voteCountFor_fold_le_length` | `Proofs/OutcomeSoundness.lean` |  |  |
| `voteCountFor_le_length` | `Proofs/OutcomeSoundness.lean` |  |  |
| `voteCountFor_perm` | `Proofs/VoteOrder.lean` |  |  |
