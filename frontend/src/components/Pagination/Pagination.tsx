import React from 'react';
import { AngleLeftIcon } from '../../assets/icons/AngleLeftIcon';
import { AngleRightIcon } from '../../assets/icons/AngleRightIcon';
import './Pagination.scss';

export interface PaginationProps {
    currentPage: number;
    totalPages: number;
    onPageChange: (page: number) => void;
    className?: string;
}

export const Pagination: React.FC<PaginationProps> = ({
                                                          currentPage,
                                                          totalPages,
                                                          onPageChange,
                                                          className = '',
                                                      }) => {
    if (totalPages <= 1) {
        return null;
    }

    const range = (start: number, end: number) => {
        const length = end - start + 1;
        return Array.from({ length }, (_, idx) => idx + start);
    };

    const getPaginationRange = (): (number | string)[] => {
        if (totalPages <= 5) {
            return range(1, totalPages);
        }

        if (currentPage <= 3) {
            return [1, 2, 3, '...', totalPages - 1, totalPages];
        }

        if (currentPage >= totalPages - 2) {
            return [1, 2, '...', totalPages - 2, totalPages - 1, totalPages];
        }

        return [
            1,
            '...',
            currentPage - 1,
            currentPage,
            currentPage + 1,
            '...',
            totalPages,
        ];
    };

    const paginationRange = getPaginationRange();

    return (
        <nav className={`pagination ${className}`} aria-label="Pagination">
            <button
                type="button"
                className="pagination__arrow"
                onClick={() => onPageChange(currentPage - 1)}
                disabled={currentPage === 1}
                aria-label="Previous page"
            >
                <AngleLeftIcon />
            </button>

            <div className="pagination__list">
                {paginationRange.map((item, index) => {
                    if (item === '...') {
                        return (
                            <span key={`dots-${index}`} className="pagination__dots">
                                ...
                            </span>
                        );
                    }

                    const page = item as number;
                    const isActive = page === currentPage;

                    return (
                        <button
                            key={index}
                            type="button"
                            className={`pagination__item ${isActive ? 'is-active' : ''}`}
                            onClick={() => onPageChange(page)}
                        >
                            {page}
                        </button>
                    );
                })}
            </div>

            <button
                type="button"
                className="pagination__arrow"
                onClick={() => onPageChange(currentPage + 1)}
                disabled={currentPage === totalPages}
                aria-label="Next page"
            >
                <AngleRightIcon />
            </button>
        </nav>
    );
};

export default Pagination;