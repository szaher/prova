import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { RequireAuth } from '../hooks/useAuth';
import { experimentsApi } from '../services/api';
import { ExperimentForm } from '../components/ExperimentForm';
import { DuplicateWarning } from '../components/ExperimentForm/DuplicateWarning';
import type { CreateExperimentRequest } from '../types';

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
      <div style={styles.container}>
        <div style={styles.content}>
          <h1 style={styles.title}>Register New Experiment</h1>

          {error && (
            <div style={styles.errorBanner}>
              <strong>Error:</strong> {error}
            </div>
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
        </div>
      </div>
    </RequireAuth>
  );
}

const styles = {
  container: {
    padding: '2rem 1rem',
  },
  content: {
    maxWidth: '800px',
    margin: '0 auto',
    backgroundColor: 'white',
    borderRadius: '8px',
    padding: '2rem',
    boxShadow: '0 2px 4px rgba(0, 0, 0, 0.1)',
  },
  title: {
    fontSize: '2rem',
    fontWeight: 'bold',
    marginBottom: '2rem',
    color: '#333',
  },
  errorBanner: {
    backgroundColor: '#fee',
    border: '1px solid #fcc',
    borderRadius: '4px',
    padding: '1rem',
    marginBottom: '1.5rem',
    color: '#c33',
  },
} as const;

export default NewExperimentPage;
