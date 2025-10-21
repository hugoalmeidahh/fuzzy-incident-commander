import { useState, useCallback } from "react";

interface UsePaginationReturn {
  currentPage: number;
  totalPages: number;
  setCurrentPage: (page: number) => void;
  setTotalPages: (pages: number) => void;
  goToNextPage: () => void;
  goToPreviousPage: () => void;
  reset: () => void;
}

export function usePagination(
  initialPage = 1,
  initialTotalPages = 1
): UsePaginationReturn {
  const [currentPage, setCurrentPage] = useState(initialPage);
  const [totalPages, setTotalPages] = useState(initialTotalPages);

  const goToNextPage = useCallback(() => {
    setCurrentPage((prev) => Math.min(prev + 1, totalPages));
  }, [totalPages]);

  const goToPreviousPage = useCallback(() => {
    setCurrentPage((prev) => Math.max(prev - 1, 1));
  }, []);

  const reset = useCallback(() => {
    setCurrentPage(1);
  }, []);

  return {
    currentPage,
    totalPages,
    setCurrentPage,
    setTotalPages,
    goToNextPage,
    goToPreviousPage,
    reset,
  };
}
