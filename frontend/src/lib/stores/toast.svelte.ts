export type ToastVariant = 'success' | 'error' | 'info' | 'warning';

export interface ToastMessage {
    id: string;
    message: string;
    variant: ToastVariant;
    duration?: number;
}

class ToastStore {
    messages = $state<ToastMessage[]>([]);

    add(message: string, variant: ToastVariant = 'info', duration = 3000) {
        const id = Math.random().toString(36).substring(2, 9);
        const toast: ToastMessage = { id, message, variant, duration };
        this.messages.push(toast);

        if (duration > 0) {
            setTimeout(() => {
                this.remove(id);
            }, duration);
        }
    }

    remove(id: string) {
        this.messages = this.messages.filter((m) => m.id !== id);
    }

    success(message: string, duration?: number) {
        this.add(message, 'success', duration);
    }

    error(message: string, duration?: number) {
        this.add(message, 'error', duration);
    }

    info(message: string, duration?: number) {
        this.add(message, 'info', duration);
    }

    warning(message: string, duration?: number) {
        this.add(message, 'warning', duration);
    }
}

export const toast = new ToastStore();
