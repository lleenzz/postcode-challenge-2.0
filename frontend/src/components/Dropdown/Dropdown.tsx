import React, { useState, useEffect, useRef } from 'react';
import { ChevronDownIcon } from "../../assets/icons/ChevronDownIcon";
import './Dropdown.scss';

interface Option {
    value: string;
    label: string;
    icon?: React.ReactNode;
}

interface DropdownProps {
    options: Option[];
    className?: string;
    size?: 'lg' | 'md';
    variant?: 'outline' | 'blue-outline' | 'black';
    disabled?: boolean;
    error?: boolean;
    placeholder?: string;
    defaultValue?: string;
    value?: string;
    onChange?: (value: string) => void;
    trigger?: React.ReactNode;
    topContent?: React.ReactNode;
}

const Dropdown: React.FC<DropdownProps> = ({
                                               options,
                                               className = '',
                                               size = 'lg',
                                               variant = 'outline',
                                               disabled = false,
                                               error = false,
                                               placeholder = 'Select',
                                               defaultValue = '',
                                               value,
                                               onChange,
                                               trigger,
                                               topContent
                                           }) => {
    const [isOpen, setIsOpen] = useState(false);
    const [selectedValue, setSelectedValue] = useState(value ?? defaultValue);


    const dropdownRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (value !== undefined) {
            setSelectedValue(value);
        }
    }, [value]);


    useEffect(() => {
        const handleClickOutside = (event: MouseEvent) => {

            if (dropdownRef.current && !dropdownRef.current.contains(event.target as Node)) {
                setIsOpen(false);
            }
        };

        if (isOpen) {
            document.addEventListener('mousedown', handleClickOutside);
        }

        return () => {
            document.removeEventListener('mousedown', handleClickOutside);
        };
    }, [isOpen]);

    const toggleDropdown = () => {
        if (!disabled) {
            setIsOpen(!isOpen);
        }
    };

    const handleTriggerKeyDown = (event: React.KeyboardEvent<HTMLButtonElement>) => {
        if (disabled || (event.key !== 'Enter' && event.key !== ' ')) return;

        event.preventDefault();
        toggleDropdown();
    };

    const handleOptionClick = (val: string) => {
        if (value === undefined) {
            setSelectedValue(val);
        }

        setIsOpen(false);

        if (onChange) {
            onChange(val);
        }
    };

    const selectedOption = options.find(
        opt => opt.value === selectedValue
    );

    return (
        <div

            ref={dropdownRef}
            className={`
                custom-dropdown-wrapper
                ${size}
                variant-${variant}
                ${isOpen ? 'is-open' : ''}
                ${disabled ? 'disabled' : ''}
                ${error ? 'is-error' : ''}
                ${className}
            `}
        >
            <button
                type="button"
                className="base-dropdown"
                onClick={toggleDropdown}
                onKeyDown={handleTriggerKeyDown}
                disabled={disabled}
                aria-expanded={isOpen}
                aria-haspopup="listbox"
            >
                {trigger ? (
                    <div className="dropdown-trigger">
                        {trigger}
                    </div>
                ) : selectedOption ? (
                    <div className="dropdown-selected">
                        {selectedOption.icon && (
                            <span className="dropdown-selected-icon">
                                {selectedOption.icon}
                            </span>
                        )}

                        <span className={selectedOption.value === '' ? 'dropdown-placeholder' : undefined}>{selectedOption.label}</span>
                    </div>
                ) : (
                    <span className="dropdown-placeholder">{placeholder}</span>
                )}
            </button>

            {!trigger && (
                <ChevronDownIcon
                    className={`
                        dropdown-arrow
                        ${isOpen ? 'rotated' : ''}
                    `}
                />
            )}

            {isOpen && (
                <div className="dropdown-list" role="listbox">
                    {topContent && (
                        <div
                            className="dropdown-top-content"
                            onClick={(event) => event.stopPropagation()}
                        >
                            {topContent}
                        </div>
                    )}

                    {options.map((opt) => {
                        const isActive = opt.value === selectedValue;

                        return (
                            <button
                                type="button"
                                key={opt.value}
                                onClick={() => handleOptionClick(opt.value)}
                                role="option"
                                aria-selected={isActive}
                                className={`
                                    dropdown-item
                                    ${isActive ? 'active' : ''}
                                `}
                            >
                                <div className="dropdown-item-content">
                                    {opt.icon && (
                                        <span className="dropdown-item-icon">
                                            {opt.icon}
                                        </span>
                                    )}

                                    <span>{opt.label}</span>
                                </div>

                                <span className="item-dot"></span>
                            </button>
                        );
                    })}
                </div>
            )}
        </div>
    );
};

export default Dropdown;
