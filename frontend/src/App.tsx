import { BrowserRouter, Routes, Route, Navigate, useLocation } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AuthProvider, RequireAuth } from './hooks/useAuth';
import { NavBar } from './components/NavBar';
import NewExperimentPage from './pages/NewExperiment';
import { Portfolio } from './pages/Portfolio';
import { ExperimentDetailPage } from './pages/ExperimentDetail';
import { ReviewSummaryPage } from './pages/ReviewSummary';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

function AppLayout() {
  const location = useLocation();

  return (
    <div style={{ minHeight: '100vh', backgroundColor: '#f5f5f5' }}>
      <NavBar currentPath={location.pathname} />
      <Routes>
        <Route path="/" element={<Navigate to="/portfolio" replace />} />
        <Route
          path="/portfolio"
          element={
            <RequireAuth minRole="viewer">
              <Portfolio />
            </RequireAuth>
          }
        />
        <Route
          path="/experiments/new"
          element={
            <RequireAuth minRole="editor">
              <NewExperimentPage />
            </RequireAuth>
          }
        />
        <Route
          path="/experiments/:experimentId"
          element={
            <RequireAuth minRole="viewer">
              <ExperimentDetailPage />
            </RequireAuth>
          }
        />
        <Route
          path="/review"
          element={
            <RequireAuth minRole="viewer">
              <ReviewSummaryPage />
            </RequireAuth>
          }
        />
      </Routes>
    </div>
  );
}

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <BrowserRouter>
          <AppLayout />
        </BrowserRouter>
      </AuthProvider>
    </QueryClientProvider>
  );
}

export default App;
