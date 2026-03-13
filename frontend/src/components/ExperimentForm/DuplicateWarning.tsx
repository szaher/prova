import React from 'react';

interface DuplicateWarningProps {
  duplicates: Array<{
    id: string;
    title: string;
    similarity_score: number;
  }>;
  onConfirm: () => void;
  onCancel: () => void;
}

export const DuplicateWarning: React.FC<DuplicateWarningProps> = ({
  duplicates,
  onConfirm,
  onCancel,
}) => {
  if (!duplicates || duplicates.length === 0) {
    return null;
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <svg
          style={styles.icon}
          width="24"
          height="24"
          viewBox="0 0 24 24"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            d="M12 2L2 7L12 12L22 7L12 2Z"
            stroke="#f57c00"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <path
            d="M2 17L12 22L22 17"
            stroke="#f57c00"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <path
            d="M2 12L12 17L22 12"
            stroke="#f57c00"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
        <h3 style={styles.title}>Potential Duplicate Experiments Found</h3>
      </div>

      <p style={styles.message}>
        The following similar experiments already exist. Are you sure you want to
        create this experiment?
      </p>

      <div style={styles.duplicatesList}>
        {duplicates.map((duplicate) => (
          <div key={duplicate.id} style={styles.duplicateItem}>
            <div style={styles.duplicateTitle}>{duplicate.title}</div>
            <div style={styles.similarityBadge}>
              {Math.round(duplicate.similarity_score * 100)}% similar
            </div>
          </div>
        ))}
      </div>

      <div style={styles.actions}>
        <button
          type="button"
          onClick={onCancel}
          style={{
            ...styles.button,
            ...styles.cancelButton,
          }}
        >
          Cancel
        </button>
        <button
          type="button"
          onClick={onConfirm}
          style={{
            ...styles.button,
            ...styles.confirmButton,
          }}
        >
          Create Anyway
        </button>
      </div>
    </div>
  );
};

const styles: Record<string, React.CSSProperties> = {
  container: {
    backgroundColor: '#fff3e0',
    border: '2px solid #f57c00',
    borderRadius: '8px',
    padding: '20px',
    marginBottom: '24px',
  },
  header: {
    display: 'flex',
    alignItems: 'center',
    gap: '12px',
    marginBottom: '12px',
  },
  icon: {
    flexShrink: 0,
  },
  title: {
    margin: 0,
    fontSize: '18px',
    fontWeight: '600',
    color: '#e65100',
  },
  message: {
    margin: '0 0 16px 0',
    fontSize: '14px',
    color: '#555',
  },
  duplicatesList: {
    marginBottom: '20px',
  },
  duplicateItem: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    padding: '12px',
    backgroundColor: '#ffffff',
    border: '1px solid #ffcc80',
    borderRadius: '4px',
    marginBottom: '8px',
  },
  duplicateTitle: {
    fontSize: '14px',
    fontWeight: '500',
    color: '#333',
    flex: 1,
  },
  similarityBadge: {
    backgroundColor: '#f57c00',
    color: 'white',
    padding: '4px 12px',
    borderRadius: '12px',
    fontSize: '13px',
    fontWeight: '500',
    flexShrink: 0,
    marginLeft: '12px',
  },
  actions: {
    display: 'flex',
    justifyContent: 'flex-end',
    gap: '12px',
  },
  button: {
    padding: '10px 20px',
    fontSize: '14px',
    fontWeight: '500',
    borderRadius: '4px',
    border: 'none',
    cursor: 'pointer',
    transition: 'background-color 0.2s, opacity 0.2s',
  },
  cancelButton: {
    backgroundColor: '#f5f5f5',
    color: '#333',
  },
  confirmButton: {
    backgroundColor: '#f57c00',
    color: 'white',
  },
};
