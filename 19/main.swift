import Foundation
import EndpointSecurity

// 1. Create the ES client context using a native Swift closure
var client: OpaquePointer? = nil

let result = es_new_client(&client) { _, message in
    let msg = message.pointee
    
    // We only care about process executions
    if msg.event_type == ES_EVENT_TYPE_NOTIFY_EXEC {
        let exec = msg.event.exec
        
        // Extract the executable path (Swift converts C string tokens automatically)
        let path = String(cString: exec.target.pointee.executable.pointee.path.data)
        
        // Extract PIDs from audit tokens
        //var targetToken = exec.target.pointee.audit_token
        let pid = audit_token_to_pid(exec.target.pointee.audit_token)
        
        //var processToken = msg.process.pointee.audit_token
        let ppid = audit_token_to_pid(msg.process.pointee.audit_token)
        
        print("[EXEC] PID \(pid) (Parent \(ppid)) executed: \(path)")
    }
}

// Check if client initialization succeeded
guard result == ES_NEW_CLIENT_RESULT_SUCCESS, let client = client else {
    print("[-] Failed to create ES client. Error code: \(result.rawValue)")
    exit(EXIT_FAILURE)
}

// 2. Subscribe to execution events
let events = [ES_EVENT_TYPE_NOTIFY_EXEC]
if es_subscribe(client, events, UInt32(events.count)) != ES_RETURN_SUCCESS {
    print("[-] Failed to subscribe to EXEC events.")
    es_delete_client(client)
    exit(EXIT_FAILURE)
}

print("[+] Subscribed! Press Ctrl+C to exit.")

// 3. Keep the Swift command-line app running
RunLoop.main.run()