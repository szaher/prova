import React, { useState } from 'react';
import { Form, Input, Button, Card, Row, Col } from 'antd';
import type { CreateExperimentRequest } from '../../types';

const { TextArea } = Input;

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

  const handleSubmit = () => {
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
    <Form layout="vertical" onFinish={handleSubmit} style={{ maxWidth: 800 }}>
      <Card title="Basic Information" size="small" style={{ marginBottom: 24 }}>
        <Form.Item
          label="Title"
          required
          validateStatus={errors.title ? 'error' : undefined}
          help={errors.title}
        >
          <Input
            name="title"
            value={formData.title}
            onChange={handleInputChange}
            onBlur={handleTitleBlur}
            disabled={isLoading}
          />
        </Form.Item>

        <Form.Item
          label="Problem Statement"
          required
          validateStatus={errors.problem_statement ? 'error' : undefined}
          help={errors.problem_statement}
        >
          <TextArea
            name="problem_statement"
            value={formData.problem_statement}
            onChange={handleInputChange}
            onBlur={handleProblemStatementBlur}
            disabled={isLoading}
            rows={4}
          />
        </Form.Item>

        <Form.Item
          label="Team"
          required
          validateStatus={errors.team ? 'error' : undefined}
          help={errors.team}
        >
          <Input
            name="team"
            value={formData.team}
            onChange={handleInputChange}
            disabled={isLoading}
          />
        </Form.Item>

        <Form.Item label="Intended Review Date">
          <Input
            type="date"
            name="intended_review_date"
            value={formData.intended_review_date}
            onChange={handleInputChange}
            disabled={isLoading}
          />
        </Form.Item>
      </Card>

      <Card title="Hypothesis" size="small" style={{ marginBottom: 24 }}>
        <Form.Item label="Statement">
          <TextArea
            name="statement"
            value={formData.hypothesis.statement}
            onChange={handleHypothesisChange}
            disabled={isLoading}
            rows={3}
          />
        </Form.Item>

        <Form.Item label="Success Criteria">
          <TextArea
            name="success_criteria"
            value={formData.hypothesis.success_criteria}
            onChange={handleHypothesisChange}
            disabled={isLoading}
            rows={3}
          />
        </Form.Item>

        <Form.Item label="Failure Criteria">
          <TextArea
            name="failure_criteria"
            value={formData.hypothesis.failure_criteria}
            onChange={handleHypothesisChange}
            disabled={isLoading}
            rows={3}
          />
        </Form.Item>
      </Card>

      <Card title="Initial Metric (Optional)" size="small" style={{ marginBottom: 24 }}>
        <Form.Item label="Name">
          <Input
            name="name"
            value={initialMetric.name}
            onChange={handleInitialMetricChange}
            disabled={isLoading}
          />
        </Form.Item>

        <Form.Item label="Unit">
          <Input
            name="unit"
            value={initialMetric.unit}
            onChange={handleInitialMetricChange}
            disabled={isLoading}
          />
        </Form.Item>

        <Row gutter={16}>
          <Col xs={24} sm={12}>
            <Form.Item label="Baseline Value">
              <Input
                type="number"
                name="baseline_value"
                value={initialMetric.baseline_value}
                onChange={handleInitialMetricChange}
                disabled={isLoading}
                step="any"
              />
            </Form.Item>
          </Col>
          <Col xs={24} sm={12}>
            <Form.Item label="Target Value">
              <Input
                type="number"
                name="target_value"
                value={initialMetric.target_value}
                onChange={handleInitialMetricChange}
                disabled={isLoading}
                step="any"
              />
            </Form.Item>
          </Col>
        </Row>
      </Card>

      <Row justify="end">
        <Button
          type="primary"
          htmlType="submit"
          loading={isLoading}
          size="large"
        >
          {isLoading ? 'Creating...' : 'Create Experiment'}
        </Button>
      </Row>
    </Form>
  );
};
