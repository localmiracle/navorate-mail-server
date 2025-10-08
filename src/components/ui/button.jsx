export function Button({ className = "", children, variant = "primary", size = "default", ...props }) {
    const baseClasses = "btn";
    const variantClasses = variant === "ghost" ? "btn-ghost" : "btn-primary";
    const sizeClasses = size === "sm" ? "btn-sm" : "";
    
    return (
      <button
        {...props}
        className={`${baseClasses} ${variantClasses} ${sizeClasses} ${className}`}
      >
        {children}
      </button>
    );
  }
  