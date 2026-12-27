import styles from "./Cursor.module.css";
export function TouchCursor() {
	return (
		<span
			hidden
			id="touchCursor"
			aria-hidden="true"
			className={styles.cursor}
		/>
	);
}
