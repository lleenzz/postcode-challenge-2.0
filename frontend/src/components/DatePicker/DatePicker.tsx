import React, { useState, useRef, useEffect, type ChangeEvent, type KeyboardEvent } from 'react';
import { CalendarIcon } from '../../assets/icons/CalendarIcon';
import { DoubleChevronLeftIcon } from '../../assets/icons/DoubleChevronLeftIcon';
import { DoubleChevronRightIcon } from '../../assets/icons/DoubleChevronRightIcon';
import './DatePicker.scss';

interface DatePickerProps {
    value?: Date | null;
    onChange?: (date: Date | null) => void;
    placeholder?: string;
    disabled?: boolean;
    className?: string;
    maxDate?: Date | null;
    minDate?: Date | null;
}

const MONTH_NAMES = [
    'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
    'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'
];
const WEEKDAYS = ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su'];

export const DatePicker: React.FC<DatePickerProps> = ({
                                                          value = null,
                                                          onChange,
                                                          placeholder = '01.01.1970',
                                                          disabled = false,
                                                          className = '',
                                                          maxDate = new Date(),
                                                          minDate = new Date(1900, 0, 1)
                                                      }) => {
    const formatDate = (date: Date | null): string => {
        if (!date || isNaN(date.getTime())) return '';
        const day = date.getDate().toString().padStart(2, '0');
        const month = (date.getMonth() + 1).toString().padStart(2, '0');
        const year = date.getFullYear();
        return `${day}.${month}.${year}`;
    };

    const resetTime = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate());

    const [isOpen, setIsOpen] = useState(false);
    const [selectedDate, setSelectedDate] = useState<Date | null>(value);
    const [inputValue, setInputValue] = useState<string>(formatDate(value));
    const [currentViewDate, setCurrentViewDate] = useState<Date>(value || new Date());
    const isDeletingRef = useRef(false);

    const wrapperRef = useRef<HTMLDivElement>(null);
    const today = new Date();

    useEffect(() => {
        setSelectedDate(value);
        setInputValue(formatDate(value));
        if (value) setCurrentViewDate(value);
    }, [value]);

    useEffect(() => {
        const handleClickOutside = (event: MouseEvent) => {
            if (wrapperRef.current && !wrapperRef.current.contains(event.target as Node)) {
                setIsOpen(false);
            }
        };
        document.addEventListener('mousedown', handleClickOutside);
        return () => document.removeEventListener('mousedown', handleClickOutside);
    }, []);

    const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
        if (e.key === 'Backspace' || e.key === 'Delete') {
            isDeletingRef.current = true;
        } else {
            isDeletingRef.current = false;
        }
    };

    const handleInputChange = (e: ChangeEvent<HTMLInputElement>) => {
        let rawVal = e.target.value;
        const digits = rawVal.replace(/\D/g, '');

        if (!digits) {
            setInputValue('');
            setSelectedDate(null);
            if (onChange) onChange(null);
            return;
        }

        const limitedDigits = digits.slice(0, 8);

        let val = '';
        const dayPart = limitedDigits.slice(0, 2);
        const monthPart = limitedDigits.slice(2, 4);
        const yearPart = limitedDigits.slice(4, 8);

        if (dayPart) val = dayPart;
        if (dayPart.length === 2 && (!isDeletingRef.current || monthPart.length > 0)) {
            val += '.';
        }
        if (monthPart) val += monthPart;
        if (monthPart.length === 2 && (!isDeletingRef.current || yearPart.length > 0)) {
            val += '.';
        }
        if (yearPart) val += yearPart;

        const parts = val.split('.');

        if (parts[0] && parts[0].length === 2) {
            const dayNum = parseInt(parts[0], 10);
            if (dayNum > 31) parts[0] = '31';
            if (dayNum === 0) parts[0] = '01';
        }

        if (parts[1] && parts[1].length === 2) {
            const monthNum = parseInt(parts[1], 10);
            if (monthNum > 12) parts[1] = '12';
            if (monthNum === 0) parts[1] = '01';
        }

        val = parts.join('.');
        setInputValue(val);

        if (limitedDigits.length === 8) {
            const dayStr = val.slice(0, 2);
            const monthStr = val.slice(3, 5);
            const yearStr = val.slice(6, 10);

            const d = parseInt(dayStr, 10);
            const m = parseInt(monthStr, 10) - 1;
            const y = parseInt(yearStr, 10);

            const maxDaysInMonth = new Date(y, m + 1, 0).getDate();
            const validDay = Math.min(d, maxDaysInMonth);

            let parsedDate = new Date(y, m, validDay);

            if (maxDate && resetTime(parsedDate) > resetTime(maxDate)) {
                parsedDate = maxDate;
            }
            if (minDate && resetTime(parsedDate) < resetTime(minDate)) {
                parsedDate = minDate;
            }

            setSelectedDate(parsedDate);
            setCurrentViewDate(parsedDate);
            setInputValue(formatDate(parsedDate));
            if (onChange) onChange(parsedDate);
        }
    };

    const handleInputBlur = () => {
        if (inputValue.length !== 10) {
            setInputValue(formatDate(selectedDate));
        } else {
            const digitsOnly = inputValue.replace(/\D/g, '');
            if (digitsOnly.length !== 8) {
                setInputValue(formatDate(selectedDate));
            }
        }
    };

    const handleSelectDay = (dayNumber: number) => {
        const newDate = new Date(year, month, dayNumber);

        if (maxDate && resetTime(newDate) > resetTime(maxDate)) return;
        if (minDate && resetTime(newDate) < resetTime(minDate)) return;

        setSelectedDate(newDate);
        setInputValue(formatDate(newDate));
        setIsOpen(false);
        if (onChange) onChange(newDate);
    };

    const handlePrevMonth = () => {
        setCurrentViewDate(new Date(currentViewDate.getFullYear(), currentViewDate.getMonth() - 1, 1));
    };

    const handleNextMonth = () => {
        setCurrentViewDate(new Date(currentViewDate.getFullYear(), currentViewDate.getMonth() + 1, 1));
    };

    const year = currentViewDate.getFullYear();
    const month = currentViewDate.getMonth();
    const firstDayOfMonth = new Date(year, month, 1).getDay();
    const startingDay = firstDayOfMonth === 0 ? 6 : firstDayOfMonth - 1;
    const daysInMonth = new Date(year, month + 1, 0).getDate();

    const isToday = (dayNum: number) => (
        today.getDate() === dayNum &&
        today.getMonth() === month &&
        today.getFullYear() === year
    );

    const isSelected = (dayNum: number) => (
        selectedDate !== null &&
        selectedDate.getDate() === dayNum &&
        selectedDate.getMonth() === month &&
        selectedDate.getFullYear() === year
    );

    const isDisabledDay = (dayNum: number) => {
        const dateToCheck = new Date(year, month, dayNum);
        if (maxDate && resetTime(dateToCheck) > resetTime(maxDate)) return true;
        if (minDate && resetTime(dateToCheck) < resetTime(minDate)) return true;
        return false;
    };

    return (
        <div
            ref={wrapperRef}
            className={`datepicker-container ${isOpen ? 'is-open' : ''} ${disabled ? 'disabled' : ''} ${className}`}
        >
            <div className="datepicker-input-wrapper">
                <input
                    type="text"
                    className="datepicker-input"
                    value={inputValue}
                    placeholder={placeholder}
                    disabled={disabled}
                    onKeyDown={handleKeyDown}
                    onChange={handleInputChange}
                    onBlur={handleInputBlur}
                />
                <button
                    type="button"
                    className="calendar-toggle-btn"
                    disabled={disabled}
                    onClick={() => !disabled && setIsOpen(!isOpen)}
                >
                    <CalendarIcon className="calendar-icon" />
                </button>
            </div>

            {isOpen && (
                <div className="datepicker-dropdown">
                    <div className="calendar-header">
                        <button type="button" className="nav-btn" onClick={handlePrevMonth} aria-label="Previous Month">
                            <DoubleChevronLeftIcon className="nav-icon" />
                        </button>
                        <span className="month-year-title">
                            {MONTH_NAMES[month]} {year}
                        </span>
                        <button type="button" className="nav-btn" onClick={handleNextMonth} aria-label="Next Month">
                            <DoubleChevronRightIcon className="nav-icon" />
                        </button>
                    </div>

                    <div className="calendar-weekdays">
                        {WEEKDAYS.map((day) => (
                            <span key={day} className="weekday-item">{day}</span>
                        ))}
                    </div>

                    <div className="calendar-grid">
                        {Array.from({ length: startingDay }).map((_, index) => (
                            <div key={`empty-${index}`} className="day-empty" />
                        ))}

                        {Array.from({ length: daysInMonth }).map((_, index) => {
                            const dayNum = index + 1;
                            const activeToday = isToday(dayNum);
                            const activeSelected = isSelected(dayNum);
                            const dayDisabled = isDisabledDay(dayNum);

                            return (
                                <button
                                    key={dayNum}
                                    type="button"
                                    disabled={dayDisabled}
                                    className={`day-btn ${activeToday ? 'is-today' : ''} ${activeSelected ? 'is-selected' : ''} ${dayDisabled ? 'is-disabled' : ''}`}
                                    onClick={() => handleSelectDay(dayNum)}
                                >
                                    {dayNum}
                                </button>
                            );
                        })}
                    </div>
                </div>
            )}
        </div>
    );
};

export default DatePicker;
