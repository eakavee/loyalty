import React, {
  createContext,
  useContext,
  useState,
  useRef,
  useCallback,
} from 'react';
import { showNotification } from '@oolio-group/design-ui-react';

interface ExportJob {
  jobId: string;
  orgId: string;
  status: 'PROCESSING' | 'COMPLETED' | 'FAILED';
  downloadUrl?: string;
  startedAt: Date;
}

interface ExportContextType {
  activeExports: Map<string, ExportJob>;
  startExport: (jobId: string, orgId: string) => void;
  getExportStatus: (jobId: string) => ExportJob | undefined;
  isExporting: (orgId: string) => boolean;
}

const ExportContext = createContext<ExportContextType | null>(null);

export const useExportContext = () => {
  const context = useContext(ExportContext);
  if (!context) {
    throw new Error('useExportContext must be used within ExportProvider');
  }
  return context;
};

export const ExportProvider: React.FC<{ children: React.ReactNode }> = ({
  children,
}) => {
  const [activeExports, setActiveExports] = useState<Map<string, ExportJob>>(
    new Map(),
  );
  const pollTimeouts = useRef<Map<string, NodeJS.Timeout>>(new Map());

  const pollExportStatus = useCallback(async (jobId: string, orgId: string) => {
    const checkStatus = async () => {
      try {
        const response = await fetch(
          `/admin/members/export/${jobId}?orgId=${orgId}`,
          {
            credentials: 'same-origin',
            headers: {
              'Content-Type': 'application/json',
            },
          },
        );
        const data = await response.json();

        if (data.status === 'COMPLETED') {
          setActiveExports(prev => {
            const newMap = new Map(prev);
            const existingJob = newMap.get(jobId);
            if (existingJob) {
              newMap.set(jobId, {
                ...existingJob,
                status: 'COMPLETED',
                downloadUrl: data.downloadUrl,
              });
            }
            return newMap;
          });

          // Clear the polling timeout
          const timeout = pollTimeouts.current.get(jobId);
          if (timeout) {
            clearTimeout(timeout);
            pollTimeouts.current.delete(jobId);
          }

          if (data.downloadUrl) {
            showNotification({
              message: 'Export completed! Downloading...',
              type: 'toast',
              style: 'positive',
            });

            // Automatically download the file
            const link = document.createElement('a');
            link.href = data.downloadUrl;
            link.download = `members_export_${new Date().toISOString()}.csv`;
            document.body.appendChild(link);
            link.click();
            document.body.removeChild(link);
          }
        } else if (data.status === 'FAILED') {
          setActiveExports(prev => {
            const newMap = new Map(prev);
            newMap.set(jobId, {
              ...newMap.get(jobId)!,
              status: 'FAILED',
            });
            return newMap;
          });

          // Clear the polling timeout
          const timeout = pollTimeouts.current.get(jobId);
          if (timeout) {
            clearTimeout(timeout);
            pollTimeouts.current.delete(jobId);
          }

          showNotification({
            message: 'Export failed. Please try again.',
            type: 'toast',
            style: 'negative',
          });
        } else {
          // Continue polling
          const timeoutId = setTimeout(() => checkStatus(), 2000);
          pollTimeouts.current.set(jobId, timeoutId);
        }
      } catch (error) {
        setActiveExports(prev => {
          const newMap = new Map(prev);
          newMap.set(jobId, {
            ...newMap.get(jobId)!,
            status: 'FAILED',
          });
          return newMap;
        });

        // Clear the polling timeout
        const timeout = pollTimeouts.current.get(jobId);
        if (timeout) {
          clearTimeout(timeout);
          pollTimeouts.current.delete(jobId);
        }

        showNotification({
          message: 'Error checking export status',
          type: 'toast',
          style: 'negative',
        });
      }
    };

    checkStatus();
  }, []);

  const startExport = useCallback(
    (jobId: string, orgId: string) => {
      const newJob: ExportJob = {
        jobId,
        orgId,
        status: 'PROCESSING',
        startedAt: new Date(),
      };

      setActiveExports(prev => {
        const newMap = new Map(prev);
        newMap.set(jobId, newJob);
        return newMap;
      });

      showNotification({
        message: 'Export started. Processing...',
        type: 'toast',
        style: 'positive',
      });

      pollExportStatus(jobId, orgId);
    },
    [pollExportStatus],
  );

  const getExportStatus = useCallback(
    (jobId: string) => {
      return activeExports.get(jobId);
    },
    [activeExports],
  );

  const isExporting = useCallback(
    (orgId: string) => {
      return Array.from(activeExports.values()).some(
        job => job.orgId === orgId && job.status === 'PROCESSING',
      );
    },
    [activeExports],
  );

  // Cleanup on unmount
  React.useEffect(() => {
    return () => {
      // Clear all polling timeouts
      const currentTimeouts = pollTimeouts.current;
      currentTimeouts.forEach(timeout => clearTimeout(timeout));
      currentTimeouts.clear();
    };
  }, []);

  return (
    <ExportContext.Provider
      value={{
        activeExports,
        startExport,
        getExportStatus,
        isExporting,
      }}
    >
      {children}
    </ExportContext.Provider>
  );
};
