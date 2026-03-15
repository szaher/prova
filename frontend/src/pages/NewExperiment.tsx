import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Typography, Card, Alert, Row, Col } from 'antd';
import { RequireAuth } from '../hooks/useAuth';
import { experimentsApi } from '../services/api';
import { ExperimentForm } from '../components/ExperimentForm';
import { DuplicateWarning } from '../components/ExperimentForm/DuplicateWarning';
import type { CreateExperimentRequest } from '../types';

const { Title } = Typography;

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

      // Success - navigate to the new experiment
      navigate(`/experiments/${response.id}`);
    } catch (err: any) {
      if (err.status === 409 && !forceCreate) {
        // Duplicate detected - show warning
        const duplicateData = err.body?.similar_experiments || [];
        setDuplicates(duplicateData);
        setShowDuplicateWarning(true);
      } else {
        // Other error - show error message
        const errorMessage = err.body?.error || err.message || 'Failed to create experiment';
        setError(errorMessage);
        console.error('Failed to create experiment:', err);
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
        <Col xs={24} sm={24} md={20} lg={16} xl={14}>
          <Card>
            <Title level={2} style={{ marginBottom: 24 }}>
              Register New Experiment
            </Title>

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

            <ExperimentForm
              onSubmit={(data) => handleSubmit(data, false)}
              isLoading={isSubmitting}
            />

            {showDuplicateWarning && (
              <DuplicateWarning
                duplicates={duplicates}
                onConfirm={handleDuplicateConfirm}
                onCancel={handleDuplicateCancel}
              />
            )}
          </Card>
        </Col>
      </Row>
    </RequireAuth>
  );
}

export default NewExperimentPage;
