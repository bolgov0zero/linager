package app.linager.android.data

import android.net.http.X509TrustManagerExtensions
import app.linager.android.core.SystemTrust
import app.linager.android.core.nameMatches
import java.security.KeyStore
import javax.net.ssl.TrustManagerFactory
import javax.net.ssl.X509TrustManager

/**
 * "Valid by the authorities of the phone" for the certificate of a web resource: the system's own ones. The application has a network security
 * configuration with a rule for one domain, and then the platform judges a chain only together with the name of the host.
 */
val AndroidTrust = SystemTrust { chain, authType, host ->
    runCatching {
        val factory = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm())
        factory.init(null as KeyStore?)
        X509TrustManagerExtensions(factory.trustManagers.filterIsInstance<X509TrustManager>().first()).checkServerTrusted(chain, authType, host)
    }.isSuccess && nameMatches(chain[0], host)
}
