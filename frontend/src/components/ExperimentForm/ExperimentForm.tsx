import React, { useState } from 'react';
import type { CreateExperimentRequest } from '../../types';

interface ExperimentFormProps {
  onSubmit: (data: CreateExperimentRequest) => void;
  onTitleBlur?: (title: string) => void;
  onProblemStatementBlur?: (problemStatement: string) => void;
  isLoading?: boolean;
}

export const ExperimentForm: React.FC<ExperimentFormProps> = ({
  onSubmit,
  onTitleBlur,
  onProblemStatementBlur,
  isLoading = false,
}) => {
  const [formData, setFormData] = useState<CreateExperimentRequest>({
    title: '',
    problem_statement: '',
    team: '',
    hypothesis: {
      statement: '',
      success_criteria: '',
      failure_criteria: '',
    },
    intended_review_date: '',
  });

  const [initialMetric, setInitialMetric] = useState({
    name: '',
    unit: '',
    baseline_value: '',
    target_value: '',
  });

  const [errors, setErrors] = useState<Record<string, string>>({});

  const handleInputChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleHypothesisChange = (
    e: React.ChangeEvent<HTMLTextAreaElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      hypothesis: {
        ...prev.hypothesis,
        [name]: value,
      },
    }));
  };

  const handleInitialMetricChange = (
    e: React.ChangeEvent<HTMLInputElement>
  ) => {
    const { name, value } = e.target;
    setInitialMetric((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleTitleBlur = () => {
    if (onTitleBlur && formData.title.trim()) {
      onTitleBlur(formData.title);
    }
  };

  const handleProblemStatementBlur = () => {
    if (onProblemStatementBlur && formData.problem_statement.trim()) {
      onProblemStatementBlur(formData.problem_statement);
    }
  };

  const validateForm = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!formData.title.trim()) {
      newErrors.title = 'Title is required';
    }

    if (!formData.problem_statement.trim()) {
      newErrors.problem_statement = 'Problem statement is required';
    }

    if (!formData.team.trim()) {
      newErrors.team = 'Team is required';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (!validateForm()) {
      return;
    }

    // Clean up intended_review_date if empty
    const submitData: CreateExperimentRequest = {
      ...formData,
      intended_review_date: formData.intended_review_date || undefined,
    };

    onSubmit(submitData);
  };

  return (
    <form onSubmit={handleSubmit} style={styles.form}>
      <div style={styles.section}>
        <h2 style={styles.sectionTitle}>Basic Information</h2>

        <div style={styles.field}>
          <label htmlFor="title" style={styles.label}>
            Title <span style={styles.required}>*</span>
          </label>
          <input
            type="text"
            id="title"
            name="title"
            value={formData.title}
            onChange={handleInputChange}
            onBlur={handleTitleBlur}
            disabled={isLoading}
            style={{
              ...styles.input,
              ...(errors.title ? styles.inputError : {}),
            }}
          />
          {errors.title && <span style={styles.error}>{errors.title}</span>}
        </div>

        <div style={styles.field}>
          <label htmlFor="problem_statement" style={styles.label}>
            Problem Statement <span style={styles.required}>*</span>
          </label>
          <textarea
            id="problem_statement"
            name="problem_statement"
            value={formData.problem_statement}
            onChange={handleInputChange}
            onBlur={handleProblemStatementBlur}
            disabled={isLoading}
            rows={4}
            style={{
              ...styles.textarea,
              ...(errors.problem_statement ? styles.inputError : {}),
            }}
          />
          {errors.problem_statement && (
            <span style={styles.error}>{errors.problem_statement}</span>
          )}
        </div>

        <div style={styles.field}>
          <label htmlFor="team" style={styles.label}>
            Team <span style={styles.required}>*</span>
          </label>
          <input
            type="text"
            id="team"
            name="team"
            value={formData.team}
            onChange={handleInputChange}
            disabled={isLoading}
            style={{
              ...styles.input,
              ...(errors.team ? styles.inputError : {}),
            }}
          />
          {errors.team && <span style={styles.error}>{errors.team}</span>}
        </div>

        <div style={styles.field}>
          <label htmlFor="intended_review_date" style={styles.label}>
            Intended Review Date
          </label>
          <input
            type="date"
            id="intended_review_date"
            name="intended_review_date"
            value={formData.intended_review_date}
            onChange={handleInputChange}
            disabled={isLoading}
            style={styles.input}
          />
        </div>
      </div>

      <div style={styles.section}>
        <h2 style={styles.sectionTitle}>Hypothesis</h2>

        <div style={styles.field}>
          <label htmlFor="statement" style={styles.label}>
            Statement
          </label>
          <textarea
            id="statement"
            name="statement"
            value={formData.hypothesis.statement}
            onChange={handleHypothesisChange}
            disabled={isLoading}
            rows={3}
            style={styles.textarea}
          />
        </div>

        <div style={styles.field}>
          <label htmlFor="success_criteria" style={styles.label}>
            Success Criteria
          </label>
          <textarea
            id="success_criteria"
            name="success_criteria"
            value={formData.hypothesis.success_criteria}
            onChange={handleHypothesisChange}
            disabled={isLoading}
            rows={3}
            style={styles.textarea}
          />
        </div>

        <div style={styles.field}>
          <label htmlFor="failure_criteria" style={styles.label}>
            Failure Criteria
          </label>
          <textarea
            id="failure_criteria"
            name="failure_criteria"
            value={formData.hypothesis.failure_criteria}
            onChange={handleHypothesisChange}
            disabled={isLoading}
            rows={3}
            style={styles.textarea}
          />
        </div>
      </div>

      <div style={styles.section}>
        <h2 style={styles.sectionTitle}>Initial Metric (Optional)</h2>

        <div style={styles.field}>
          <label htmlFor="metric_name" style={styles.label}>
            Name
          </label>
          <input
            type="text"
            id="metric_name"
            name="name"
            value={initialMetric.name}
            onChange={handleInitialMetricChange}
            disabled={isLoading}
            style={styles.input}
          />
        </div>

        <div style={styles.field}>
          <label htmlFor="metric_unit" style={styles.label}>
            Unit
          </label>
          <input
            type="text"
            id="metric_unit"
            name="unit"
            value={initialMetric.unit}
            onChange={handleInitialMetricChange}
            disabled={isLoading}
            style={styles.input}
          />
        </div>

        <div style={styles.fieldRow}>
          <div style={styles.field}>
            <label htmlFor="baseline_value" style={styles.label}>
              Baseline Value
            </label>
            <input
              type="number"
              id="baseline_value"
              name="baseline_value"
              value={initialMetric.baseline_value}
              onChange={handleInitialMetricChange}
              disabled={isLoading}
              step="any"
              style={styles.input}
            />
          </div>

          <div style={styles.field}>
            <label htmlFor="target_value" style={styles.label}>
              Target Value
            </label>
            <input
              type="number"
              id="target_value"
              name="target_value"
              value={initialMetric.target_value}
              onChange={handleInitialMetricChange}
              disabled={isLoading}
              step="any"
              style={styles.input}
            />
          </div>
        </div>
      </div>

      <div style={styles.actions}>
        <button
          type="submit"
          disabled={isLoading}
          style={{
            ...styles.button,
            ...styles.submitButton,
            ...(isLoading ? styles.buttonDisabled : {}),
          }}
        >
          {isLoading ? 'Creating...' : 'Create Experiment'}
        </button>
      </div>
    </form>
  );
};

const styles: Record<string, React.CSSProperties> = {
  form: {
    maxWidth: '800px',
    margin: '0 auto',
    padding: '20px',
  },
  section: {
    marginBottom: '32px',
    padding: '20px',
    backgroundColor: '#f9f9f9',
    borderRadius: '8px',
    border: '1px solid #e0e0e0',
  },
  sectionTitle: {
    fontSize: '20px',
    fontWeight: '600',
    marginBottom: '16px',
    marginTop: '0',
    color: '#333',
  },
  field: {
    marginBottom: '16px',
    flex: '1',
  },
  fieldRow: {
    display: 'flex',
    gap: '16px',
  },
  label: {
    display: 'block',
    marginBottom: '6px',
    fontWeight: '500',
    fontSize: '14px',
    color: '#555',
  },
  required: {
    color: '#d32f2f',
  },
  input: {
    width: '100%',
    padding: '10px 12px',
    fontSize: '14px',
    border: '1px solid #ccc',
    borderRadius: '4px',
    boxSizing: 'border-box',
    fontFamily: 'inherit',
  },
  textarea: {
    width: '100%',
    padding: '10px 12px',
    fontSize: '14px',
    border: '1px solid #ccc',
    borderRadius: '4px',
    boxSizing: 'border-box',
    fontFamily: 'inherit',
    resize: 'vertical',
  },
  inputError: {
    borderColor: '#d32f2f',
  },
  error: {
    display: 'block',
    marginTop: '4px',
    fontSize: '13px',
    color: '#d32f2f',
  },
  actions: {
    display: 'flex',
    justifyContent: 'flex-end',
    marginTop: '24px',
  },
  button: {
    padding: '12px 24px',
    fontSize: '16px',
    fontWeight: '500',
    borderRadius: '4px',
    border: 'none',
    cursor: 'pointer',
    transition: 'background-color 0.2s',
  },
  submitButton: {
    backgroundColor: '#1976d2',
    color: 'white',
  },
  buttonDisabled: {
    backgroundColor: '#999',
    cursor: 'not-allowed',
  },
};
