import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Typography, Card, Alert, Row, Col } from 'antd';
import { ExperimentOutlined } from '@ant-design/icons';
import { RequireAuth } from '../hooks/useAuth';
import { experimentsApi } from '../services/api';
import { ExperimentForm } from '../components/ExperimentForm';
import { DuplicateWarning } from '../components/ExperimentForm/DuplicateWarning';
import type { CreateExperimentRequest } from '../types';

const { Title, Text } = Typography;

interface SimilarExperiment {
  id: string;
  title: string;
  similarity_score: number;
}

function NewExperimentPage() {
  const navigate = useNavigate();
  const [duplicates, setDuplicates] = useState<SimilarExperiment[]>([]);
  const [showDuplicateWarning, setShowDuplicateWarning] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [formData, setFormData] = useState<CreateExperimentRequest | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (data: CreateExperimentRequest, forceCreate = false) => {
    setIsSubmitting(true);
    setError(null);
    setFormData(data);

    try {
      const response = await experimentsApi.create(data);
      navigate(`/experiments/${response.id}`);
    } catch (err: any) {
      if (err.status === 409 && !forceCreate) {
        const duplicateData = err.body?.similar_experiments || [];
        setDuplicates(duplicateData);
        setShowDuplicateWarning(true);
      } else {
        const errorMessage = err.body?.error || err.message || 'Failed to create experiment';
        setError(errorMessage);
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleDuplicateConfirm = async () => {
    setShowDuplicateWarning(false);
    if (formData) {
      await handleSubmit(formData, true);
    }
  };

  const handleDuplicateCancel = () => {
    setShowDuplicateWarning(false);
    setDuplicates([]);
  };

  return (
    <RequireAuth minRole="editor">
      <Row justify="center" style={{ padding: '32px 16px' }}>
        <Col xs={24} sm={24} md={22} lg={18} xl={16}>
          <div style={{ marginBottom: 24 }}>
            <Title level={2} style={{ marginBottom: 4 }}>
              <ExperimentOutlined style={{ marginRight: 8 }} />
              Register New Experiment
            </Title>
            <Text type="secondary">
              Walk through each step to register your experiment with all the context needed for disciplined evaluation.
            </Text>
          </div>

          {error && (
            <Alert
              message="Error"
              description={error}
              type="error"
              showIcon
              closable
              onClose={() => setError(null)}
              style={{ marginBottom: 24 }}
            />
          )}

          {showDuplicateWarning && (
            <DuplicateWarning
              duplicates={duplicates}
              onConfirm={handleDuplicateConfirm}
              onCancel={handleDuplicateCancel}
            />
          )}

          <Card>
            <ExperimentForm
              onSubmit={(data) => handleSubmit(data, false)}
              isLoading={isSubmitting}
            />
          </Card>
        </Col>
      </Row>
    </RequireAuth>
  );
}

export default NewExperimentPage;
