export function Resolution() {
  return (
    <label id="quality" hidden>
      解像度
      <select id="resolution" defaultValue="auto">
        <option value="auto">自動</option>
        <option value="0">原寸</option>
        <option value="2160">2160p</option>
        <option value="1440">1440p</option>
        <option value="1080">1080p</option>
        <option value="900">900p</option>
        <option value="720">720p</option>
        <option value="480">480p</option>
      </select>
    </label>
  )
}
