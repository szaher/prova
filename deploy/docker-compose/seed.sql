-- AI Experiment Hub - Seed Data
-- Creates realistic experiments across all statuses, with supporting data
-- Run: docker-compose exec db psql -U aiexphub -d aiexphub -f /seed/seed.sql

BEGIN;

-- ============================================================
-- USERS
-- ============================================================
INSERT INTO users (subject_id, display_name, email, role, is_active) VALUES
  ('dev-admin',       'Dev Admin',       'admin@acme.ai',     'admin',  true),
  ('sarah-chen',      'Sarah Chen',      'sarah.chen@acme.ai','editor', true),
  ('marcus-johnson',  'Marcus Johnson',  'marcus.j@acme.ai',  'editor', true),
  ('priya-patel',     'Priya Patel',     'priya.p@acme.ai',   'editor', true),
  ('alex-rivera',     'Alex Rivera',     'alex.r@acme.ai',    'editor', true),
  ('jordan-kim',      'Jordan Kim',      'jordan.k@acme.ai',  'viewer', true),
  ('taylor-nguyen',   'Taylor Nguyen',   'taylor.n@acme.ai',  'viewer', true)
ON CONFLICT (subject_id) DO NOTHING;

-- ============================================================
-- EXPERIMENT 1: Active - LLM Customer Support Agent
-- Well-documented, scored, with hypothesis, metrics, spend, MVP items
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at)
VALUES ('a0000001-0000-0000-0000-000000000001',
  'LLM-Powered Customer Support Agent',
  'Our Tier-1 customer support handles 12,000 tickets/month with an average resolution time of 4.2 hours. 68% of these are repetitive questions answerable from existing knowledge base articles. We hypothesize an LLM agent can auto-resolve at least 40% of Tier-1 tickets, reducing average resolution time to under 15 minutes for those cases.',
  'AI Platform', 'sarah-chen', 'Sarah Chen', 'active', 'draft',
  CURRENT_DATE + INTERVAL '21 days', NOW() - INTERVAL '45 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000001-0000-0000-0000-000000000001',
  'An LLM agent trained on our knowledge base can auto-resolve Tier-1 support tickets with customer satisfaction scores comparable to human agents.',
  'Auto-resolution rate >= 40% of Tier-1 tickets; CSAT >= 4.0/5.0; average resolution time < 15 minutes; escalation rate < 10%',
  'Auto-resolution rate < 25% OR CSAT < 3.5/5.0 OR escalation rate > 20%');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000001-0000-0000-0000-000000000001', 'Auto-Resolution Rate', '%', 0, 40, 32, 'Percentage of Tier-1 tickets fully resolved by LLM without human intervention'),
  ('a0000001-0000-0000-0000-000000000001', 'Avg Resolution Time (auto)', 'minutes', 252, 15, 8.4, 'Average time from ticket creation to resolution for auto-resolved tickets'),
  ('a0000001-0000-0000-0000-000000000001', 'CSAT Score', 'score', 3.8, 4.0, 4.2, 'Post-resolution customer satisfaction survey (1-5 scale)'),
  ('a0000001-0000-0000-0000-000000000001', 'Escalation Rate', '%', NULL, 10, 7.3, 'Percentage of LLM-handled tickets escalated to human agent');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000001-0000-0000-0000-000000000001', 15000.00, 'USD', 'OpenAI API costs - Month 1', CURRENT_DATE - INTERVAL '30 days', 'sarah-chen'),
  ('a0000001-0000-0000-0000-000000000001', 18500.00, 'USD', 'OpenAI API costs - Month 2 (increased volume)', CURRENT_DATE - INTERVAL '5 days', 'sarah-chen'),
  ('a0000001-0000-0000-0000-000000000001', 8000.00, 'USD', 'Engineer time - RAG pipeline development (2 weeks)', CURRENT_DATE - INTERVAL '40 days', 'sarah-chen'),
  ('a0000001-0000-0000-0000-000000000001', 2500.00, 'USD', 'Vector DB hosting (Pinecone)', CURRENT_DATE - INTERVAL '15 days', 'sarah-chen');

INSERT INTO scores (experiment_id, impact, feasibility, evidence_strength, strategic_alignment, cost_efficiency, composite_score, scored_by)
VALUES ('a0000001-0000-0000-0000-000000000001', 5, 4, 4, 5, 3, 4.20, 'dev-admin');

INSERT INTO artifacts (experiment_id, title, artifact_type, url, added_by) VALUES
  ('a0000001-0000-0000-0000-000000000001', 'RAG Architecture Design Doc', 'document', 'https://docs.acme.ai/experiments/llm-support/architecture', 'sarah-chen'),
  ('a0000001-0000-0000-0000-000000000001', 'Live Demo Recording', 'demo', 'https://drive.acme.ai/demos/llm-support-agent-v2', 'sarah-chen'),
  ('a0000001-0000-0000-0000-000000000001', 'GitHub Repository', 'repository', 'https://github.com/acme-ai/support-agent', 'sarah-chen'),
  ('a0000001-0000-0000-0000-000000000001', 'Grafana Dashboard', 'dashboard', 'https://grafana.acme.ai/d/llm-support-metrics', 'marcus-johnson');

INSERT INTO mvp_feature_items (experiment_id, name, description, priority, acceptance_criteria, is_completed, is_in_scope, sort_order) VALUES
  ('a0000001-0000-0000-0000-000000000001', 'Knowledge Base Ingestion', 'Ingest all KB articles into vector store', 'must_have', 'All 2,400 KB articles indexed with < 5% error rate', true, true, 1),
  ('a0000001-0000-0000-0000-000000000001', 'Ticket Classification', 'Classify incoming tickets as auto-resolvable or not', 'must_have', 'Classification accuracy > 90%', true, true, 2),
  ('a0000001-0000-0000-0000-000000000001', 'Response Generation', 'Generate contextual responses from KB', 'must_have', 'Response relevance score > 85%', true, true, 3),
  ('a0000001-0000-0000-0000-000000000001', 'Human Escalation Path', 'Seamless handoff to human agent when confidence is low', 'must_have', 'Escalation triggers when confidence < 0.7', false, true, 4),
  ('a0000001-0000-0000-0000-000000000001', 'Multi-language Support', 'Support EN, ES, FR, DE', 'should_have', 'Same quality metrics across supported languages', false, true, 5),
  ('a0000001-0000-0000-0000-000000000001', 'Sentiment Analysis', 'Detect frustrated customers and auto-escalate', 'nice_to_have', 'Detect negative sentiment with > 80% accuracy', false, true, 6),
  ('a0000001-0000-0000-0000-000000000001', 'Voice Channel', 'Support voice-based interactions', 'nice_to_have', NULL, false, false, 7);

INSERT INTO comments (experiment_id, author_id, content, created_at) VALUES
  ('a0000001-0000-0000-0000-000000000001', 'marcus-johnson', 'The RAG pipeline latency dropped to 1.2s after switching to the hybrid retrieval approach. Huge improvement!', NOW() - INTERVAL '10 days'),
  ('a0000001-0000-0000-0000-000000000001', 'priya-patel', 'I tested with Spanish tickets and the quality is noticeably worse. Should we prioritize multi-language before scaling?', NOW() - INTERVAL '5 days'),
  ('a0000001-0000-0000-0000-000000000001', 'sarah-chen', 'Good catch @Priya. Lets keep multi-language as should-have for now and focus on nailing the English experience first.', NOW() - INTERVAL '4 days');

-- Add reply to a comment
INSERT INTO comments (experiment_id, author_id, parent_id, content, created_at)
SELECT 'a0000001-0000-0000-0000-000000000001', 'jordan-kim', c.id,
  'Agreed with Sarah. The English metrics are looking great — lets not dilute focus.',
  NOW() - INTERVAL '3 days'
FROM comments c WHERE c.author_id = 'sarah-chen' AND c.experiment_id = 'a0000001-0000-0000-0000-000000000001' LIMIT 1;

INSERT INTO market_analyses (experiment_id, tam_value, tam_source, tam_confidence, sam_value, sam_source, sam_confidence, som_value, som_source, som_confidence, assessed_at)
VALUES ('a0000001-0000-0000-0000-000000000001', 8500000000, 'Gartner 2025 AI in Customer Service Report', 'high', 420000000, 'Internal market sizing - enterprise mid-market', 'medium', 12000000, 'Current support volume x cost savings', 'high', CURRENT_DATE - INTERVAL '30 days');

INSERT INTO roi_projections (experiment_id, costs, benefits, payback_period_months, discount_rate, npv, projection_date)
VALUES ('a0000001-0000-0000-0000-000000000001',
  '[{"name":"API costs","amount":200000,"period":"annual"},{"name":"Engineering","amount":120000,"period":"annual"},{"name":"Infrastructure","amount":30000,"period":"annual"}]',
  '[{"name":"Tier-1 agent cost reduction","amount":480000,"period":"annual"},{"name":"Faster resolution CSAT uplift","amount":60000,"period":"annual"}]',
  8, 0.10, 385000, CURRENT_DATE - INTERVAL '20 days');

INSERT INTO risk_entries (experiment_id, category, description, likelihood, impact, mitigation) VALUES
  ('a0000001-0000-0000-0000-000000000001', 'technical', 'LLM hallucinations produce incorrect answers leading to customer frustration', 3, 4, 'Confidence thresholds + human review for edge cases + continuous fine-tuning'),
  ('a0000001-0000-0000-0000-000000000001', 'regulatory', 'PII exposure in LLM context windows', 2, 5, 'PII scrubbing pipeline before LLM ingestion + data retention policies'),
  ('a0000001-0000-0000-0000-000000000001', 'operational', 'Knowledge base articles become stale, reducing answer quality', 3, 3, 'Weekly KB freshness checks + automated stale content alerts');


-- ============================================================
-- EXPERIMENT 2: Under Review - Predictive Inventory Optimization
-- Complete data, ready for decision
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at)
VALUES ('a0000002-0000-0000-0000-000000000002',
  'ML Predictive Inventory Optimization',
  'Our supply chain team overstocks by 23% on average, tying up $4.2M in excess inventory quarterly. Stockouts cost us an estimated $800K/quarter in lost sales. We believe an ML demand forecasting model can reduce overstock by 30% while cutting stockouts by 50%.',
  'Data Science', 'marcus-johnson', 'Marcus Johnson', 'under_review', 'ready_for_review',
  CURRENT_DATE + INTERVAL '7 days', NOW() - INTERVAL '90 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000002-0000-0000-0000-000000000002',
  'A gradient-boosted demand forecasting model using historical sales, seasonality, and external signals can predict weekly SKU demand within 15% MAPE.',
  'MAPE <= 15%; overstock reduction >= 30%; stockout reduction >= 50%; model inference < 500ms',
  'MAPE > 25% OR overstock reduction < 15% OR stockout increase');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000002-0000-0000-0000-000000000002', 'Forecast MAPE', '%', 34, 15, 12.8, 'Mean Absolute Percentage Error on held-out test set'),
  ('a0000002-0000-0000-0000-000000000002', 'Overstock Reduction', '%', 0, 30, 28, 'Reduction in excess inventory value vs baseline period'),
  ('a0000002-0000-0000-0000-000000000002', 'Stockout Rate', '%', 8.5, 4.25, 3.9, 'Percentage of SKUs with zero inventory when ordered'),
  ('a0000002-0000-0000-0000-000000000002', 'Inference Latency', 'ms', NULL, 500, 180, 'P99 model inference time per SKU batch');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000002-0000-0000-0000-000000000002', 25000.00, 'USD', 'Data engineering - pipeline build', CURRENT_DATE - INTERVAL '80 days', 'marcus-johnson'),
  ('a0000002-0000-0000-0000-000000000002', 12000.00, 'USD', 'GPU training costs (AWS p4d instances)', CURRENT_DATE - INTERVAL '60 days', 'marcus-johnson'),
  ('a0000002-0000-0000-0000-000000000002', 8000.00, 'USD', 'MLflow + model registry hosting', CURRENT_DATE - INTERVAL '30 days', 'marcus-johnson'),
  ('a0000002-0000-0000-0000-000000000002', 35000.00, 'USD', 'Data scientist salary allocation (3 months)', CURRENT_DATE - INTERVAL '10 days', 'marcus-johnson');

INSERT INTO scores (experiment_id, impact, feasibility, evidence_strength, strategic_alignment, cost_efficiency, composite_score, scored_by)
VALUES ('a0000002-0000-0000-0000-000000000002', 5, 4, 5, 4, 4, 4.40, 'dev-admin');

INSERT INTO artifacts (experiment_id, title, artifact_type, url, added_by) VALUES
  ('a0000002-0000-0000-0000-000000000002', 'Model Performance Report', 'report', 'https://mlflow.acme.ai/experiments/inventory-v3/report', 'marcus-johnson'),
  ('a0000002-0000-0000-0000-000000000002', 'A/B Test Results Dashboard', 'dashboard', 'https://looker.acme.ai/dashboards/inventory-ab-test', 'marcus-johnson');

INSERT INTO decisions (experiment_id, decision_type, rationale, reviewer_id, reviewer_name, created_at)
VALUES ('a0000002-0000-0000-0000-000000000002', 'standardize',
  'All success criteria met or exceeded. MAPE of 12.8% beats our 15% target. Recommend standardizing across all product categories. Estimated $3.2M annual savings.',
  'dev-admin', 'Dev Admin', NOW() - INTERVAL '2 days');

INSERT INTO comments (experiment_id, author_id, content, created_at) VALUES
  ('a0000002-0000-0000-0000-000000000002', 'dev-admin', 'Impressive results. The MAPE improvement alone justifies the spend. What does the rollout plan look like?', NOW() - INTERVAL '3 days'),
  ('a0000002-0000-0000-0000-000000000002', 'marcus-johnson', 'Rollout plan: Phase 1 - top 500 SKUs (2 weeks), Phase 2 - all categories (6 weeks), Phase 3 - automated retraining pipeline (4 weeks).', NOW() - INTERVAL '2 days');

INSERT INTO market_analyses (experiment_id, tam_value, tam_source, tam_confidence, sam_value, sam_source, sam_confidence, som_value, som_source, som_confidence)
VALUES ('a0000002-0000-0000-0000-000000000002', 4200000000, 'McKinsey Supply Chain AI Report', 'high', 180000000, 'Retail vertical focus', 'medium', 5200000, 'Internal cost savings projection', 'high');


-- ============================================================
-- EXPERIMENT 3: Proposed - Document Intelligence Pipeline
-- Newly created, minimal data, missing baseline
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at)
VALUES ('a0000003-0000-0000-0000-000000000003',
  'Intelligent Document Processing Pipeline',
  'Legal and compliance teams manually review 3,000+ contracts/month, spending an average of 45 minutes per document. Key clause extraction and risk identification are error-prone (estimated 12% miss rate). An AI-powered document intelligence pipeline could automate extraction and flag high-risk clauses.',
  'AI Platform', 'priya-patel', 'Priya Patel', 'proposed', 'draft',
  CURRENT_DATE + INTERVAL '30 days', NOW() - INTERVAL '3 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000003-0000-0000-0000-000000000003',
  'A fine-tuned document understanding model can extract key clauses from contracts with accuracy comparable to experienced legal reviewers.',
  'Clause extraction F1 >= 0.92; processing time < 2 minutes per document; false negative rate on high-risk clauses < 3%',
  'F1 < 0.85 OR processing time > 10 minutes OR false negative rate > 8%');

INSERT INTO comments (experiment_id, author_id, content, created_at) VALUES
  ('a0000003-0000-0000-0000-000000000003', 'priya-patel', 'Initial research suggests GPT-4 with few-shot prompting can get us to ~85% F1. Fine-tuning on our contract corpus should push us past 90%. Need to assess data sensitivity first.', NOW() - INTERVAL '2 days'),
  ('a0000003-0000-0000-0000-000000000003', 'alex-rivera', 'I can help with the data pipeline. We have a similar extraction setup for invoices that could be adapted.', NOW() - INTERVAL '1 day');


-- ============================================================
-- EXPERIMENT 4: Paused - Autonomous Code Review Bot
-- Was active but paused due to resource constraints
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at)
VALUES ('a0000004-0000-0000-0000-000000000004',
  'AI Code Review Assistant',
  'Engineering teams spend 3-5 hours/week on code reviews. Review quality varies significantly across teams, with some teams catching only 40% of issues found in post-release audits. An AI assistant could provide consistent, fast first-pass reviews and catch common patterns.',
  'Developer Experience', 'alex-rivera', 'Alex Rivera', 'paused', 'draft',
  CURRENT_DATE + INTERVAL '45 days', NOW() - INTERVAL '60 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000004-0000-0000-0000-000000000004',
  'An LLM-based code review bot can identify common code quality issues, security vulnerabilities, and style violations with low false positive rate.',
  'Precision >= 80% on identified issues; review time reduction >= 30%; developer satisfaction >= 4.0/5.0',
  'Precision < 60% OR developer satisfaction < 3.0 OR false positive rate > 40%');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000004-0000-0000-0000-000000000004', 'Issue Detection Precision', '%', NULL, 80, 62, 'Precision of auto-detected code issues confirmed by human reviewer'),
  ('a0000004-0000-0000-0000-000000000004', 'Review Time Reduction', '%', 0, 30, 18, 'Reduction in human review time when bot pre-review is available'),
  ('a0000004-0000-0000-0000-000000000004', 'Developer Satisfaction', 'score', NULL, 4.0, 3.4, 'Survey score from developers using the bot (1-5)');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000004-0000-0000-0000-000000000004', 5000.00, 'USD', 'API costs - pilot month', CURRENT_DATE - INTERVAL '45 days', 'alex-rivera'),
  ('a0000004-0000-0000-0000-000000000004', 12000.00, 'USD', 'Engineer time - integration work', CURRENT_DATE - INTERVAL '40 days', 'alex-rivera');

INSERT INTO comments (experiment_id, author_id, content, created_at) VALUES
  ('a0000004-0000-0000-0000-000000000004', 'alex-rivera', 'Pausing this experiment. The false positive rate is too high and the team doing the integration was pulled to a P0 incident. Will revisit with GPT-5 when it launches.', NOW() - INTERVAL '15 days'),
  ('a0000004-0000-0000-0000-000000000004', 'dev-admin', 'Makes sense. The precision needs to improve significantly before this provides net value. Keep the infra warm so we can restart quickly.', NOW() - INTERVAL '14 days');

INSERT INTO risk_entries (experiment_id, category, description, likelihood, impact, mitigation) VALUES
  ('a0000004-0000-0000-0000-000000000004', 'technical', 'High false positive rate erodes developer trust and adoption', 4, 4, 'Confidence scoring + allow developers to dismiss with feedback for fine-tuning'),
  ('a0000004-0000-0000-0000-000000000004', 'operational', 'Code sent to external LLM API may violate data policies', 3, 5, 'Self-hosted model or enterprise API with data processing agreement');


-- ============================================================
-- EXPERIMENT 5: Closed (Stopped) - Synthetic Data Generation
-- Failed experiment with stop decision
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at, closed_at)
VALUES ('a0000005-0000-0000-0000-000000000005',
  'Synthetic Training Data Generator',
  'ML model training is bottlenecked by labeled data availability. Our labeling pipeline produces ~500 labeled samples/week at $2.50/sample. Synthetic data generation could 10x our training data volume at a fraction of the cost.',
  'ML Infrastructure', 'marcus-johnson', 'Marcus Johnson', 'closed', 'reviewed',
  CURRENT_DATE - INTERVAL '20 days', NOW() - INTERVAL '120 days', NOW() - INTERVAL '20 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000005-0000-0000-0000-000000000005',
  'Diffusion-based synthetic data can augment real training data to improve model accuracy on downstream tasks without introducing distribution shift.',
  'Model accuracy with synthetic augmentation >= accuracy with 2x real data; FID score < 50; cost per sample < $0.10',
  'Model accuracy degrades > 2% OR synthetic data introduces measurable distribution shift (KL divergence > 0.5)');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000005-0000-0000-0000-000000000005', 'Model Accuracy (augmented)', '%', 78.4, 82.0, 74.1, 'Downstream task accuracy when trained with synthetic augmentation'),
  ('a0000005-0000-0000-0000-000000000005', 'FID Score', 'score', NULL, 50, 127, 'Frechet Inception Distance between real and synthetic distributions'),
  ('a0000005-0000-0000-0000-000000000005', 'Cost per Sample', 'USD', 2.50, 0.10, 0.08, 'Cost to generate one synthetic labeled sample');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000005-0000-0000-0000-000000000005', 45000.00, 'USD', 'GPU compute for diffusion model training', CURRENT_DATE - INTERVAL '90 days', 'marcus-johnson'),
  ('a0000005-0000-0000-0000-000000000005', 15000.00, 'USD', 'Data scientist time (6 weeks)', CURRENT_DATE - INTERVAL '60 days', 'marcus-johnson');

INSERT INTO scores (experiment_id, impact, feasibility, evidence_strength, strategic_alignment, cost_efficiency, composite_score, scored_by)
VALUES ('a0000005-0000-0000-0000-000000000005', 4, 2, 2, 3, 2, 2.60, 'dev-admin');

INSERT INTO decisions (experiment_id, decision_type, rationale, reviewer_id, reviewer_name, created_at)
VALUES ('a0000005-0000-0000-0000-000000000005', 'stop',
  'While cost per sample target was met, synthetic data quality was insufficient. FID score of 127 (target: 50) indicates significant distribution mismatch. Models trained with synthetic augmentation showed 4.3% accuracy degradation. Stopping experiment — will revisit when next-gen diffusion architectures mature.',
  'dev-admin', 'Dev Admin', NOW() - INTERVAL '20 days');

INSERT INTO comments (experiment_id, author_id, content, created_at) VALUES
  ('a0000005-0000-0000-0000-000000000005', 'marcus-johnson', 'The distribution shift problem was worse than expected. Conditional generation helps somewhat but not enough to beat the threshold.', NOW() - INTERVAL '25 days'),
  ('a0000005-0000-0000-0000-000000000005', 'dev-admin', 'Good discipline in stopping. The $60K spend gave us clear evidence that current synthetic approaches dont work for our use case. Valuable learning.', NOW() - INTERVAL '20 days');


-- ============================================================
-- EXPERIMENT 6: Closed (Productized) - Anomaly Detection
-- Successful experiment that was productized
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at, closed_at)
VALUES ('a0000006-0000-0000-0000-000000000006',
  'Real-Time Transaction Anomaly Detection',
  'Fraud detection rules catch only 72% of fraudulent transactions, with a 5% false positive rate that blocks legitimate customers. An ML-based anomaly detection system could improve detection while reducing false positives, saving an estimated $2.1M annually.',
  'Risk & Fraud', 'priya-patel', 'Priya Patel', 'closed', 'reviewed',
  CURRENT_DATE - INTERVAL '60 days', NOW() - INTERVAL '180 days', NOW() - INTERVAL '60 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000006-0000-0000-0000-000000000006',
  'An ensemble of isolation forest and autoencoder models can detect fraudulent transactions in real-time with higher accuracy and lower false positive rate than rule-based systems.',
  'Fraud detection rate >= 92%; false positive rate <= 2%; inference latency < 50ms; estimated savings >= $1.5M/year',
  'Detection rate < 80% OR false positive rate > 5% (same as baseline) OR latency > 200ms');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000006-0000-0000-0000-000000000006', 'Fraud Detection Rate', '%', 72, 92, 94.7, 'Percentage of confirmed fraudulent transactions detected'),
  ('a0000006-0000-0000-0000-000000000006', 'False Positive Rate', '%', 5.0, 2.0, 1.3, 'Percentage of legitimate transactions incorrectly flagged'),
  ('a0000006-0000-0000-0000-000000000006', 'Inference Latency (P99)', 'ms', NULL, 50, 28, 'P99 model inference time'),
  ('a0000006-0000-0000-0000-000000000006', 'Annual Savings', 'USD', 0, 1500000, 2300000, 'Estimated annual savings from fraud reduction + false positive reduction');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000006-0000-0000-0000-000000000006', 40000.00, 'USD', 'Data engineering + feature store', CURRENT_DATE - INTERVAL '160 days', 'priya-patel'),
  ('a0000006-0000-0000-0000-000000000006', 20000.00, 'USD', 'Model training + experimentation', CURRENT_DATE - INTERVAL '140 days', 'priya-patel'),
  ('a0000006-0000-0000-0000-000000000006', 15000.00, 'USD', 'Production deployment + monitoring', CURRENT_DATE - INTERVAL '90 days', 'priya-patel');

INSERT INTO scores (experiment_id, impact, feasibility, evidence_strength, strategic_alignment, cost_efficiency, composite_score, scored_by)
VALUES ('a0000006-0000-0000-0000-000000000006', 5, 5, 5, 5, 5, 5.00, 'dev-admin');

INSERT INTO decisions (experiment_id, decision_type, rationale, reviewer_id, reviewer_name, created_at)
VALUES ('a0000006-0000-0000-0000-000000000006', 'productize',
  'All metrics exceeded targets significantly. 94.7% detection rate (target: 92%), 1.3% FPR (target: 2%), and $2.3M projected savings (target: $1.5M). Model is stable in production for 3 months. Approved for full productization with dedicated team ownership transfer.',
  'dev-admin', 'Dev Admin', NOW() - INTERVAL '60 days');

INSERT INTO mvp_feature_items (experiment_id, name, description, priority, is_completed, is_in_scope, sort_order) VALUES
  ('a0000006-0000-0000-0000-000000000006', 'Feature Store Integration', 'Real-time feature computation from transaction stream', 'must_have', true, true, 1),
  ('a0000006-0000-0000-0000-000000000006', 'Model Ensemble Pipeline', 'Isolation forest + autoencoder ensemble with weighted voting', 'must_have', true, true, 2),
  ('a0000006-0000-0000-0000-000000000006', 'Real-time Scoring API', 'Sub-50ms inference endpoint for transaction scoring', 'must_have', true, true, 3),
  ('a0000006-0000-0000-0000-000000000006', 'Monitoring Dashboard', 'Real-time model performance monitoring with drift detection', 'must_have', true, true, 4),
  ('a0000006-0000-0000-0000-000000000006', 'Automated Retraining', 'Weekly model retraining with new labeled fraud data', 'should_have', true, true, 5);

INSERT INTO gtm_strategies (experiment_id, target_audience, value_proposition, channels, pricing_model, launch_timeline_start, launch_timeline_end, readiness_level)
VALUES ('a0000006-0000-0000-0000-000000000006', 'Internal risk and payments teams, expanding to merchant partners',
  'Real-time ML fraud detection with 95%+ accuracy and <30ms latency, reducing false positives by 75% vs rule-based systems',
  ARRAY['internal-platform', 'partner-api'], 'internal-cost-center', CURRENT_DATE - INTERVAL '90 days', CURRENT_DATE - INTERVAL '60 days', 'launched');


-- ============================================================
-- EXPERIMENT 7: Active - Personalized Recommendation Engine
-- Early stage active, some metrics, no decision yet
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at)
VALUES ('a0000007-0000-0000-0000-000000000007',
  'AI Personalized Product Recommendations',
  'Current recommendation engine uses collaborative filtering with 2.1% CTR and 0.8% conversion rate. Newer transformer-based models show promise for capturing sequential purchase patterns and context. Target: 40% CTR improvement.',
  'Growth Engineering', 'alex-rivera', 'Alex Rivera', 'active', 'draft',
  CURRENT_DATE + INTERVAL '35 days', NOW() - INTERVAL '20 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000007-0000-0000-0000-000000000007',
  'A transformer-based sequential recommendation model (BERT4Rec variant) can outperform collaborative filtering by capturing temporal purchase patterns.',
  'CTR >= 2.9% (40% improvement); conversion rate >= 1.1%; model serving latency < 100ms; A/B test statistical significance p < 0.05',
  'CTR improvement < 15% OR conversion rate drops OR latency > 200ms');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000007-0000-0000-0000-000000000007', 'Click-Through Rate', '%', 2.1, 2.9, 2.6, 'Recommendation CTR in A/B test treatment group'),
  ('a0000007-0000-0000-0000-000000000007', 'Conversion Rate', '%', 0.8, 1.1, 0.95, 'Purchase conversion from recommendation clicks');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000007-0000-0000-0000-000000000007', 8000.00, 'USD', 'GPU training + serving costs', CURRENT_DATE - INTERVAL '10 days', 'alex-rivera');

INSERT INTO competitive_entries (experiment_id, competitor_name, description, feature_scores) VALUES
  ('a0000007-0000-0000-0000-000000000007', 'Amazon Personalize', 'AWS managed recommendation service', '{"accuracy": 4, "latency": 5, "customization": 2, "cost": 3}'),
  ('a0000007-0000-0000-0000-000000000007', 'Algolia Recommend', 'Search-integrated recommendations', '{"accuracy": 3, "latency": 5, "customization": 3, "cost": 4}'),
  ('a0000007-0000-0000-0000-000000000007', 'Our Model (BERT4Rec)', 'Custom transformer-based model', '{"accuracy": 4, "latency": 4, "customization": 5, "cost": 3}');


-- ============================================================
-- EXPERIMENT 8: Proposed - AI Meeting Summarizer (no owner baseline - stale)
-- Incomplete experiment to show "missing baseline" and "stale" indicators
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at, updated_at)
VALUES ('a0000008-0000-0000-0000-000000000008',
  'AI Meeting Notes & Action Item Extractor',
  'Engineering teams spend 2+ hours/week writing meeting notes. Action items from meetings are lost 40% of the time. An AI summarizer connected to Zoom/Teams could auto-generate structured notes with extracted action items.',
  'Developer Experience', 'taylor-nguyen', 'Taylor Nguyen', 'proposed', 'draft',
  CURRENT_DATE - INTERVAL '10 days', NOW() - INTERVAL '50 days', NOW() - INTERVAL '50 days');

-- No hypothesis, no metrics, no spend — deliberately incomplete to show as "incomplete" in dashboard


-- ============================================================
-- EXPERIMENT 9: Active - Computer Vision Quality Inspection
-- Active with rich business analysis data
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at)
VALUES ('a0000009-0000-0000-0000-000000000009',
  'Computer Vision Defect Detection for Manufacturing QA',
  'Manual visual inspection of manufactured components catches 88% of defects but is slow (45 seconds/unit) and inconsistent across shifts. A computer vision system could provide consistent, faster inspection with higher defect catch rates.',
  'Industrial AI', 'sarah-chen', 'Sarah Chen', 'active', 'draft',
  CURRENT_DATE + INTERVAL '28 days', NOW() - INTERVAL '35 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000009-0000-0000-0000-000000000009',
  'A YOLOv8-based defect detection model can identify manufacturing defects faster and more accurately than manual inspection.',
  'Defect detection rate >= 97%; false positive rate < 1%; inspection time < 5 seconds/unit; works across all 12 defect categories',
  'Detection rate < 92% OR false positive rate > 3% OR cannot generalize across defect types');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000009-0000-0000-0000-000000000009', 'Defect Detection Rate', '%', 88, 97, 95.2, 'Percentage of actual defects correctly identified'),
  ('a0000009-0000-0000-0000-000000000009', 'False Positive Rate', '%', 2.1, 1.0, 0.8, 'Percentage of good units incorrectly flagged as defective'),
  ('a0000009-0000-0000-0000-000000000009', 'Inspection Time', 'seconds', 45, 5, 3.2, 'Time per unit for full inspection'),
  ('a0000009-0000-0000-0000-000000000009', 'Defect Categories Covered', 'count', 12, 12, 10, 'Number of defect types the model can detect');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000009-0000-0000-0000-000000000009', 6000.00, 'USD', 'Camera hardware + edge compute devices', CURRENT_DATE - INTERVAL '30 days', 'sarah-chen'),
  ('a0000009-0000-0000-0000-000000000009', 3500.00, 'USD', 'Image labeling (Labelbox)', CURRENT_DATE - INTERVAL '25 days', 'sarah-chen'),
  ('a0000009-0000-0000-0000-000000000009', 4000.00, 'USD', 'GPU training', CURRENT_DATE - INTERVAL '15 days', 'sarah-chen');

INSERT INTO scores (experiment_id, impact, feasibility, evidence_strength, strategic_alignment, cost_efficiency, composite_score, scored_by)
VALUES ('a0000009-0000-0000-0000-000000000009', 4, 4, 4, 3, 4, 3.80, 'dev-admin');

INSERT INTO market_analyses (experiment_id, tam_value, tam_source, tam_confidence, sam_value, sam_source, sam_confidence, som_value, som_source, som_confidence)
VALUES ('a0000009-0000-0000-0000-000000000009', 6100000000, 'MarketsAndMarkets - Machine Vision Market 2025', 'high', 310000000, 'Manufacturing QA segment', 'medium', 4500000, 'Internal deployment + 2 partner facilities', 'high');

INSERT INTO roi_projections (experiment_id, costs, benefits, payback_period_months, discount_rate, npv, projection_date)
VALUES ('a0000009-0000-0000-0000-000000000009',
  '[{"name":"Hardware (cameras + edge)","amount":50000,"period":"one-time"},{"name":"Model maintenance","amount":24000,"period":"annual"},{"name":"Cloud inference","amount":12000,"period":"annual"}]',
  '[{"name":"Inspector labor savings","amount":180000,"period":"annual"},{"name":"Defect escape reduction","amount":95000,"period":"annual"},{"name":"Throughput increase","amount":60000,"period":"annual"}]',
  4, 0.08, 520000, CURRENT_DATE - INTERVAL '10 days');

INSERT INTO risk_entries (experiment_id, category, description, likelihood, impact, mitigation) VALUES
  ('a0000009-0000-0000-0000-000000000009', 'technical', 'Model accuracy degrades with lighting changes on factory floor', 3, 3, 'Augmentation with varied lighting conditions + periodic recalibration'),
  ('a0000009-0000-0000-0000-000000000009', 'operational', 'Factory workers resist adoption fearing job displacement', 2, 4, 'Position as augmentation tool, not replacement; involve workers in training data labeling'),
  ('a0000009-0000-0000-0000-000000000009', 'market', 'Competitors release off-the-shelf solutions that are cheaper', 2, 3, 'Our model is customized to our specific defect types — hard to replicate');

INSERT INTO mvp_feature_items (experiment_id, name, description, priority, is_completed, is_in_scope, sort_order) VALUES
  ('a0000009-0000-0000-0000-000000000009', 'Core Detection Model', 'YOLOv8 model trained on 10 defect categories', 'must_have', true, true, 1),
  ('a0000009-0000-0000-0000-000000000009', 'Edge Deployment', 'Model running on NVIDIA Jetson at inspection station', 'must_have', true, true, 2),
  ('a0000009-0000-0000-0000-000000000009', 'Operator Dashboard', 'Real-time defect visualization for operators', 'must_have', false, true, 3),
  ('a0000009-0000-0000-0000-000000000009', 'Remaining 2 Defect Types', 'Train model on micro-crack and surface oxidation', 'should_have', false, true, 4),
  ('a0000009-0000-0000-0000-000000000009', 'Automated Reject Mechanism', 'Physical reject gate triggered by model', 'nice_to_have', false, true, 5);


-- ============================================================
-- EXPERIMENT 10: Closed (Continue) - NLP Sentiment Dashboard
-- Decided to continue, still in progress
-- ============================================================
INSERT INTO experiments (id, title, problem_statement, team, owner_id, owner_name, status, review_state, intended_review_date, created_at, closed_at)
VALUES ('a0000010-0000-0000-0000-000000000010',
  'NLP Customer Sentiment Analysis Dashboard',
  'Product teams lack real-time visibility into customer sentiment across support channels, app reviews, and social media. Decisions about feature priority are made with 2-week-old survey data. An NLP pipeline could provide near-real-time sentiment tracking.',
  'Product Intelligence', 'jordan-kim', 'Jordan Kim', 'closed', 'reviewed',
  CURRENT_DATE - INTERVAL '15 days', NOW() - INTERVAL '75 days', NOW() - INTERVAL '15 days');

INSERT INTO hypotheses (experiment_id, statement, success_criteria, failure_criteria)
VALUES ('a0000010-0000-0000-0000-000000000010',
  'A multi-source NLP sentiment pipeline can provide actionable product sentiment signals with less than 24-hour latency.',
  'Sentiment classification accuracy >= 85%; data freshness < 24 hours; product teams use dashboard weekly; at least 3 feature decisions influenced',
  'Accuracy < 75% OR product teams dont adopt within 30 days');

INSERT INTO metrics (experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description) VALUES
  ('a0000010-0000-0000-0000-000000000010', 'Sentiment Accuracy', '%', NULL, 85, 87.3, 'Multi-class sentiment classification accuracy (positive/negative/neutral)'),
  ('a0000010-0000-0000-0000-000000000010', 'Data Freshness', 'hours', 336, 24, 4, 'Lag from customer feedback to dashboard availability'),
  ('a0000010-0000-0000-0000-000000000010', 'Weekly Active Users', 'count', 0, 10, 8, 'Number of product team members using dashboard weekly');

INSERT INTO spend_records (experiment_id, amount, currency, description, recorded_date, recorded_by) VALUES
  ('a0000010-0000-0000-0000-000000000010', 12000.00, 'USD', 'NLP model fine-tuning + API costs', CURRENT_DATE - INTERVAL '60 days', 'jordan-kim'),
  ('a0000010-0000-0000-0000-000000000010', 5000.00, 'USD', 'Dashboard development (Streamlit)', CURRENT_DATE - INTERVAL '40 days', 'jordan-kim');

INSERT INTO decisions (experiment_id, decision_type, rationale, reviewer_id, reviewer_name, created_at)
VALUES ('a0000010-0000-0000-0000-000000000010', 'continue',
  'Sentiment accuracy and data freshness targets met. Adoption is growing but not yet at target. Continue for another quarter with focus on increasing adoption through Slack integration and weekly digest emails to product leads.',
  'dev-admin', 'Dev Admin', NOW() - INTERVAL '15 days');

-- ============================================================
-- HISTORY ENTRIES (status changes for realistic timelines)
-- ============================================================
INSERT INTO history_entries (experiment_id, entry_type, new_value, changed_by, created_at) VALUES
  -- Exp 1: proposed -> active
  ('a0000001-0000-0000-0000-000000000001', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '40 days'),
  -- Exp 2: proposed -> active -> under_review
  ('a0000002-0000-0000-0000-000000000002', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '85 days'),
  ('a0000002-0000-0000-0000-000000000002', 'status_change', '{"from":"active","to":"under_review"}', 'dev-admin', NOW() - INTERVAL '5 days'),
  -- Exp 4: proposed -> active -> paused
  ('a0000004-0000-0000-0000-000000000004', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '55 days'),
  ('a0000004-0000-0000-0000-000000000004', 'status_change', '{"from":"active","to":"paused"}', 'alex-rivera', NOW() - INTERVAL '15 days'),
  -- Exp 5: proposed -> active -> under_review -> closed
  ('a0000005-0000-0000-0000-000000000005', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '110 days'),
  ('a0000005-0000-0000-0000-000000000005', 'status_change', '{"from":"active","to":"under_review"}', 'marcus-johnson', NOW() - INTERVAL '25 days'),
  ('a0000005-0000-0000-0000-000000000005', 'status_change', '{"from":"under_review","to":"closed"}', 'dev-admin', NOW() - INTERVAL '20 days'),
  -- Exp 6: proposed -> active -> under_review -> closed
  ('a0000006-0000-0000-0000-000000000006', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '170 days'),
  ('a0000006-0000-0000-0000-000000000006', 'status_change', '{"from":"active","to":"under_review"}', 'priya-patel', NOW() - INTERVAL '65 days'),
  ('a0000006-0000-0000-0000-000000000006', 'status_change', '{"from":"under_review","to":"closed"}', 'dev-admin', NOW() - INTERVAL '60 days'),
  -- Exp 7: proposed -> active
  ('a0000007-0000-0000-0000-000000000007', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '15 days'),
  -- Exp 9: proposed -> active
  ('a0000009-0000-0000-0000-000000000009', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '30 days'),
  -- Exp 10: proposed -> active -> under_review -> closed
  ('a0000010-0000-0000-0000-000000000010', 'status_change', '{"from":"proposed","to":"active"}', 'dev-admin', NOW() - INTERVAL '70 days'),
  ('a0000010-0000-0000-0000-000000000010', 'status_change', '{"from":"active","to":"under_review"}', 'jordan-kim', NOW() - INTERVAL '20 days'),
  ('a0000010-0000-0000-0000-000000000010', 'status_change', '{"from":"under_review","to":"closed"}', 'dev-admin', NOW() - INTERVAL '15 days');

-- ============================================================
-- IDEAS (Innovation Pipeline)
-- ============================================================

-- Idea 1: P1 Ideation, high votes
INSERT INTO ideas (id, title, problem_description, proposed_approach, expected_impact,
  category_id, submitter_id, pipeline_stage, status, vote_count, created_at)
SELECT 'b0000001-0000-0000-0000-000000000001',
  'Automated Model Performance Monitoring',
  'ML models in production degrade over time due to data drift, but we only discover issues when customers complain. We need proactive monitoring that detects performance degradation before it impacts users.',
  'Build a lightweight monitoring service that tracks prediction distributions and alerts on statistical divergence from training baselines.',
  'Reduce mean-time-to-detect model degradation from 14 days to under 4 hours. Prevent revenue loss estimated at $50K per undetected drift event.',
  id, 'sarah-chen', 'p1_ideation', 'submitted', 5,
  NOW() - INTERVAL '10 days'
FROM idea_categories WHERE name = 'Operational Efficiency' LIMIT 1;

-- Idea 2: P2 Hypothesis, linked to experiment
INSERT INTO ideas (id, title, problem_description, proposed_approach, expected_impact,
  category_id, submitter_id, pipeline_stage, status, vote_count,
  experiment_id, created_at)
SELECT 'b0000002-0000-0000-0000-000000000002',
  'AI-Powered Code Documentation Generator',
  'Engineering teams spend ~15% of their time writing and maintaining documentation. Much of this could be automated using LLMs that understand code context.',
  'Fine-tune a code-aware LLM to generate docstrings, README updates, and API docs from source code changes.',
  'Save each engineer 3-4 hours/week on documentation tasks while improving documentation coverage from 40% to 85%.',
  id, 'alex-rivera', 'p2_hypothesis', 'in_progress', 8,
  'a0000007-0000-0000-0000-000000000007',
  NOW() - INTERVAL '25 days'
FROM idea_categories WHERE name = 'Cost Reduction' LIMIT 1;

-- Idea 3: P1 Ideation, leadership sponsored
INSERT INTO ideas (id, title, problem_description, proposed_approach, expected_impact,
  category_id, submitter_id, pipeline_stage, status, vote_count,
  is_leadership_sponsored, created_at)
SELECT 'b0000003-0000-0000-0000-000000000003',
  'Enterprise Knowledge Graph for Cross-Team Discovery',
  'Teams frequently duplicate work because there is no centralized way to discover what other teams have built, experimented with, or learned. Tribal knowledge is lost when people change roles.',
  'Build a knowledge graph that indexes experiments, documents, Slack discussions, and code repos to enable semantic search across the organization.',
  'Reduce duplicate experiments by 60% and accelerate onboarding for new team members by providing instant access to institutional knowledge.',
  id, 'dev-admin', 'p1_ideation', 'submitted', 12,
  true,
  NOW() - INTERVAL '5 days'
FROM idea_categories WHERE name = 'Research' LIMIT 1;

-- Idea 4: P1, low votes, archived
INSERT INTO ideas (id, title, problem_description, proposed_approach, expected_impact,
  category_id, submitter_id, pipeline_stage, status, vote_count, created_at)
SELECT 'b0000004-0000-0000-0000-000000000004',
  'Chatbot for Internal IT Helpdesk',
  'IT helpdesk receives 200+ tickets/week for password resets, VPN issues, and software installation. Most are repetitive and could be handled by a chatbot.',
  'Deploy an off-the-shelf chatbot with custom FAQ training.',
  'Reduce IT ticket volume by 40% and free up helpdesk staff for complex issues.',
  id, 'jordan-kim', 'p1_ideation', 'archived', 1,
  NOW() - INTERVAL '30 days'
FROM idea_categories WHERE name = 'Operational Efficiency' LIMIT 1;

-- Idea 5: P3 MVP stage
INSERT INTO ideas (id, title, problem_description, proposed_approach, expected_impact,
  category_id, submitter_id, pipeline_stage, status, vote_count, created_at)
SELECT 'b0000005-0000-0000-0000-000000000005',
  'Predictive Employee Attrition Model',
  'Annual employee turnover is 18%, costing an estimated $45K per departure in recruitment and training. HR currently has no early warning system for at-risk employees.',
  'Train a gradient boosted model on anonymized HR signals (engagement surveys, tenure patterns, peer review timing) to flag at-risk employees 90 days in advance.',
  'Enable proactive retention interventions, targeting a 25% reduction in voluntary attrition within the first year.',
  id, 'priya-patel', 'p3_mvp', 'in_progress', 15,
  NOW() - INTERVAL '60 days'
FROM idea_categories WHERE name = 'Revenue Growth' LIMIT 1;

-- Votes
INSERT INTO idea_votes (idea_id, voter_id) VALUES
  ('b0000001-0000-0000-0000-000000000001', 'marcus-johnson'),
  ('b0000001-0000-0000-0000-000000000001', 'priya-patel'),
  ('b0000001-0000-0000-0000-000000000001', 'alex-rivera'),
  ('b0000001-0000-0000-0000-000000000001', 'jordan-kim'),
  ('b0000001-0000-0000-0000-000000000001', 'taylor-nguyen'),
  ('b0000002-0000-0000-0000-000000000002', 'sarah-chen'),
  ('b0000002-0000-0000-0000-000000000002', 'marcus-johnson'),
  ('b0000002-0000-0000-0000-000000000002', 'priya-patel'),
  ('b0000002-0000-0000-0000-000000000002', 'jordan-kim'),
  ('b0000002-0000-0000-0000-000000000002', 'taylor-nguyen'),
  ('b0000002-0000-0000-0000-000000000002', 'dev-admin'),
  ('b0000002-0000-0000-0000-000000000002', 'alex-rivera'),
  ('b0000003-0000-0000-0000-000000000003', 'sarah-chen'),
  ('b0000003-0000-0000-0000-000000000003', 'marcus-johnson'),
  ('b0000003-0000-0000-0000-000000000003', 'priya-patel'),
  ('b0000003-0000-0000-0000-000000000003', 'alex-rivera'),
  ('b0000003-0000-0000-0000-000000000003', 'jordan-kim'),
  ('b0000003-0000-0000-0000-000000000003', 'taylor-nguyen'),
  ('b0000005-0000-0000-0000-000000000005', 'sarah-chen'),
  ('b0000005-0000-0000-0000-000000000005', 'marcus-johnson'),
  ('b0000005-0000-0000-0000-000000000005', 'alex-rivera'),
  ('b0000005-0000-0000-0000-000000000005', 'jordan-kim'),
  ('b0000005-0000-0000-0000-000000000005', 'taylor-nguyen'),
  ('b0000005-0000-0000-0000-000000000005', 'dev-admin')
ON CONFLICT DO NOTHING;

-- Stage transitions for ideas that advanced
INSERT INTO idea_stage_transitions (idea_id, from_stage, to_stage, rationale, actor_id, actor_name, is_fast_track) VALUES
  ('b0000002-0000-0000-0000-000000000002', 'p1_ideation', 'p2_hypothesis',
   'Strong community support with 8 votes. Clear problem statement and measurable expected impact. Approved to proceed with hypothesis validation.',
   'dev-admin', 'Dev Admin', false),
  ('b0000005-0000-0000-0000-000000000005', 'p1_ideation', 'p2_hypothesis',
   'High strategic value confirmed by leadership. 15 votes from the community. HR team is eager to partner.',
   'dev-admin', 'Dev Admin', false),
  ('b0000005-0000-0000-0000-000000000005', 'p2_hypothesis', 'p3_mvp',
   'Hypothesis validated: pilot model achieved 78% accuracy in predicting attrition 60 days out. Moving to MVP to test with real retention interventions.',
   'priya-patel', 'Priya Patel', false);

-- Idea comments
INSERT INTO idea_comments (idea_id, author_id, content, created_at) VALUES
  ('b0000001-0000-0000-0000-000000000001', 'marcus-johnson',
   'This is a real pain point. We had a model silently degrade for 3 weeks last quarter before anyone noticed.',
   NOW() - INTERVAL '8 days'),
  ('b0000001-0000-0000-0000-000000000001', 'priya-patel',
   'Could we leverage the existing Grafana infrastructure for the alerting piece?',
   NOW() - INTERVAL '6 days'),
  ('b0000003-0000-0000-0000-000000000003', 'sarah-chen',
   'Love this idea. The duplicate work problem is real — we discovered 3 teams building similar RAG pipelines independently.',
   NOW() - INTERVAL '3 days'),
  ('b0000003-0000-0000-0000-000000000003', 'alex-rivera',
   'We should start with indexing the experiment hub data as a first use case. Meta but useful!',
   NOW() - INTERVAL '2 days'),
  ('b0000005-0000-0000-0000-000000000005', 'dev-admin',
   'The privacy considerations here are critical. Make sure the model only uses aggregated, anonymized signals.',
   NOW() - INTERVAL '45 days');

-- Reply to a comment
INSERT INTO idea_comments (idea_id, author_id, content, parent_id, created_at)
SELECT 'b0000001-0000-0000-0000-000000000001', 'sarah-chen',
  'Great suggestion! Grafana already has statistical functions we could use for drift detection.',
  c.id, NOW() - INTERVAL '5 days'
FROM idea_comments c
WHERE c.author_id = 'priya-patel' AND c.idea_id = 'b0000001-0000-0000-0000-000000000001'
LIMIT 1;

-- ============================================================
-- ACTIVITY EVENTS (Timeline seed data)
-- Sample events for demo/development purposes
-- ============================================================
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at) VALUES
  (gen_random_uuid(), 'experiment_created', 'experiment', 'a0000001-0000-0000-0000-000000000001', 'LLM-Powered Customer Support Agent', 'sarah-chen', 'Sarah Chen', 'Created experiment "LLM-Powered Customer Support Agent"', '{}', NOW() - INTERVAL '45 days'),
  (gen_random_uuid(), 'status_changed', 'experiment', 'a0000001-0000-0000-0000-000000000001', 'LLM-Powered Customer Support Agent', 'sarah-chen', 'Sarah Chen', 'Status changed from proposed to active', '{"from_status":"proposed","to_status":"active"}', NOW() - INTERVAL '40 days'),
  (gen_random_uuid(), 'spend_added', 'experiment', 'a0000001-0000-0000-0000-000000000001', 'LLM-Powered Customer Support Agent', 'sarah-chen', 'Sarah Chen', 'Recorded spend: $12000.00 USD', '{"amount":12000,"currency":"USD"}', NOW() - INTERVAL '38 days'),
  (gen_random_uuid(), 'metric_updated', 'experiment', 'a0000001-0000-0000-0000-000000000001', 'LLM-Powered Customer Support Agent', 'sarah-chen', 'Sarah Chen', 'Updated metric "Auto-Resolution Rate"', '{"metric_name":"Auto-Resolution Rate"}', NOW() - INTERVAL '30 days'),
  (gen_random_uuid(), 'artifact_added', 'experiment', 'a0000001-0000-0000-0000-000000000001', 'LLM-Powered Customer Support Agent', 'sarah-chen', 'Sarah Chen', 'Added artifact "Architecture Design Doc"', '{"artifact_title":"Architecture Design Doc"}', NOW() - INTERVAL '35 days'),
  (gen_random_uuid(), 'experiment_created', 'experiment', 'a0000002-0000-0000-0000-000000000002', 'Predictive Maintenance ML Pipeline', 'marcus-johnson', 'Marcus Johnson', 'Created experiment "Predictive Maintenance ML Pipeline"', '{}', NOW() - INTERVAL '60 days'),
  (gen_random_uuid(), 'status_changed', 'experiment', 'a0000002-0000-0000-0000-000000000002', 'Predictive Maintenance ML Pipeline', 'marcus-johnson', 'Marcus Johnson', 'Status changed from proposed to active', '{"from_status":"proposed","to_status":"active"}', NOW() - INTERVAL '55 days'),
  (gen_random_uuid(), 'decision_recorded', 'experiment', 'a0000002-0000-0000-0000-000000000002', 'Predictive Maintenance ML Pipeline', 'dev-admin', 'Dev Admin', 'Decision: continue', '{"decision_type":"continue"}', NOW() - INTERVAL '20 days'),
  (gen_random_uuid(), 'experiment_created', 'experiment', 'a0000003-0000-0000-0000-000000000003', 'AI-Driven Code Review Assistant', 'priya-patel', 'Priya Patel', 'Created experiment "AI-Driven Code Review Assistant"', '{}', NOW() - INTERVAL '30 days'),
  (gen_random_uuid(), 'owner_changed', 'experiment', 'a0000003-0000-0000-0000-000000000003', 'AI-Driven Code Review Assistant', 'dev-admin', 'Dev Admin', 'Owner changed from Priya Patel to Alex Rivera', '{"from_owner":"Priya Patel","to_owner":"Alex Rivera"}', NOW() - INTERVAL '25 days'),
  (gen_random_uuid(), 'idea_submitted', 'idea', 'b0000001-0000-0000-0000-000000000001', 'ML Model Monitoring Dashboard', 'priya-patel', 'Priya Patel', 'Submitted idea "ML Model Monitoring Dashboard"', '{}', NOW() - INTERVAL '20 days'),
  (gen_random_uuid(), 'idea_stage_transition', 'idea', 'b0000001-0000-0000-0000-000000000001', 'ML Model Monitoring Dashboard', 'dev-admin', 'Dev Admin', 'Stage transition: p1_ideation → p2_hypothesis', '{"from_stage":"p1_ideation","to_stage":"p2_hypothesis"}', NOW() - INTERVAL '12 days'),
  (gen_random_uuid(), 'idea_submitted', 'idea', 'b0000002-0000-0000-0000-000000000002', 'Automated A/B Test Analysis', 'sarah-chen', 'Sarah Chen', 'Submitted idea "Automated A/B Test Analysis"', '{}', NOW() - INTERVAL '15 days'),
  (gen_random_uuid(), 'idea_submitted', 'idea', 'b0000003-0000-0000-0000-000000000003', 'AI-Powered Search & Discovery', 'marcus-johnson', 'Marcus Johnson', 'Submitted idea "AI-Powered Search & Discovery"', '{}', NOW() - INTERVAL '10 days'),
  (gen_random_uuid(), 'idea_stage_transition', 'idea', 'b0000003-0000-0000-0000-000000000003', 'AI-Powered Search & Discovery', 'dev-admin', 'Dev Admin', 'Stage transition: p1_ideation → p3_mvp (fast-track)', '{"from_stage":"p1_ideation","to_stage":"p3_mvp"}', NOW() - INTERVAL '5 days'),
  (gen_random_uuid(), 'spend_added', 'experiment', 'a0000002-0000-0000-0000-000000000002', 'Predictive Maintenance ML Pipeline', 'marcus-johnson', 'Marcus Johnson', 'Recorded spend: $25000.00 USD', '{"amount":25000,"currency":"USD"}', NOW() - INTERVAL '15 days'),
  (gen_random_uuid(), 'experiment_created', 'experiment', 'a0000005-0000-0000-0000-000000000005', 'Document Understanding Pipeline', 'alex-rivera', 'Alex Rivera', 'Created experiment "Document Understanding Pipeline"', '{}', NOW() - INTERVAL '10 days'),
  (gen_random_uuid(), 'status_changed', 'experiment', 'a0000005-0000-0000-0000-000000000005', 'Document Understanding Pipeline', 'alex-rivera', 'Alex Rivera', 'Status changed from proposed to active', '{"from_status":"proposed","to_status":"active"}', NOW() - INTERVAL '8 days'),
  (gen_random_uuid(), 'metric_updated', 'experiment', 'a0000002-0000-0000-0000-000000000002', 'Predictive Maintenance ML Pipeline', 'marcus-johnson', 'Marcus Johnson', 'Updated metric "Prediction Accuracy"', '{"metric_name":"Prediction Accuracy"}', NOW() - INTERVAL '3 days'),
  (gen_random_uuid(), 'idea_submitted', 'idea', 'b0000005-0000-0000-0000-000000000005', 'Privacy-Preserving AI Training', 'alex-rivera', 'Alex Rivera', 'Submitted idea "Privacy-Preserving AI Training"', '{}', NOW() - INTERVAL '2 days');

COMMIT;
