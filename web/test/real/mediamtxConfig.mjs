// The MediaMTX configuration of the real-stack suite. Every listener is on loopback and on a port
// the suite picked; only the features the browser tests use are switched on.

/** Returns the YAML for one MediaMTX process that authorises through mtx-ui's callback port and records to recordDir. */
export function mediaMtxConfig({ ports, callbackPort, recordDir }) {
  const local = (port) => `127.0.0.1:${port}`;
  return `logLevel: warn
api: yes
apiAddress: ${local(ports.mtxApi)}
metrics: yes
metricsAddress: ${local(ports.mtxMetrics)}
pprof: no
playback: yes
playbackAddress: ${local(ports.mtxPlayback)}
rtsp: yes
rtspAddress: ${local(ports.mtxRtsp)}
rtspTransports: [tcp]
rtpAddress: ${local(ports.mtxRtp)}
rtcpAddress: ${local(ports.mtxRtcp)}
rtmp: no
srt: no
hls: no
moq: no
webrtc: yes
webrtcAddress: ${local(ports.mtxWebRtc)}
webrtcLocalUDPAddress: ${local(ports.mtxWebRtcUdp)}
webrtcIPsFromInterfaces: no
webrtcAdditionalHosts: [127.0.0.1]
authMethod: http
authHTTPAddress: http://127.0.0.1:${callbackPort}/api/v1/mtx/auth
authHTTPExclude: []
paths:
  all_others:
    record: yes
    recordPath: ${recordDir}/%path/%Y-%m-%d_%H-%M-%S-%f
    recordFormat: fmp4
    recordSegmentDuration: 2s
`;
}
