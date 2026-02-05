import React, { useState, useEffect, useRef } from 'react';
import { BrowserRouter as Router, Routes, Route, Link, useNavigate, useParams, useLocation } from 'react-router-dom';
import { Search, Database, Cpu, Activity, Box, Hash, User, ExternalLink, ChevronRight, LayoutGrid, Clock, Package, AlertCircle } from 'lucide-react';
import axios from 'axios';

// API instance with base URL prefix (proxied by Vite)
const api = axios.create({
    baseURL: '/api'
});

const EthLogo = ({ size = 24, className = "" }) => (
    <svg width={size} height={size} viewBox="0 0 32 32" className={className} fill="none" xmlns="http://www.w3.org/2000/svg">
        <path d="M15.927 23.998L7.53 18.233L15.927 32L24.323 18.233L15.927 23.998Z" fill="#8C8C8C" />
        <path d="M15.927 0L7.53 13.918L15.927 19.683L24.323 13.918L15.927 0Z" fill="#3C3C3D" />
        <path d="M15.927 19.683L24.323 13.918L15.927 8.014V19.683Z" fill="#161616" />
        <path d="M7.53 13.918L15.927 19.683V8.014L7.53 13.918Z" fill="#343434" />
        <path d="M15.927 32V23.998L24.323 18.233L15.927 32Z" fill="#8C8C8C" />
        <path d="M7.53 18.233L15.927 32V23.998L7.53 18.233Z" fill="#3C3C3D" />
        <path d="M15.927 19.683L24.323 13.918L15.927 11.139V19.683Z" fill="#161616" />
        <path d="M15.927 11.139L7.53 13.918L15.927 19.683V11.139Z" fill="#343434" />
    </svg>
);

const BtcLogo = ({ size = 24, className = "" }) => (
    <svg width={size} height={size} viewBox="0 0 32 32" className={className} fill="none" xmlns="http://www.w3.org/2000/svg">
        <circle cx="16" cy="16" r="16" fill="#F7931A" />
        <path d="M23.189 15.421c0.395-2.636-1.611-4.053-4.351-5.004l0.887-3.557-2.162-0.539-0.864 3.465c-0.569-0.142-1.155-0.276-1.741-0.408l0.87-3.488-2.16-0.539-0.887 3.555c-0.471-0.108-0.931-0.215-1.381-0.328l0.002-0.009-2.981-0.744-0.575 2.308s1.604 0.368 1.571 0.39c0.876 0.219 1.034 0.799 1.009 1.259l-1.011 4.054c0.06 0.015 0.138 0.038 0.224 0.071l-0.226-0.057-1.417 5.681c-0.107 0.267-0.379 0.667-0.99 0.515 0.022 0.032-1.571-0.392-1.571-0.392l-1.071 2.473 2.812 0.702c0.523 0.13 1.037 0.266 1.543 0.396l-0.896 3.596 2.16 0.539 0.887-3.559c0.59 0.161 1.161 0.311 1.722 0.453l-0.882 3.541 2.161 0.539 0.897-3.593c3.688 0.697 6.46 0.416 7.625-2.921 0.939-2.687-0.046-4.237-1.992-5.242 1.417-0.327 2.484-1.259 2.768-3.186zm-4.949 6.969c-0.669 2.686-5.192 1.234-6.66 0.869l1.188-4.764c1.47 0.366 6.182 1.09 5.472 3.895zm0.669-7.006c-0.611 2.449-4.381 1.206-5.604 0.901l1.08-4.327c1.222 0.304 5.161 0.871 4.524 3.426z" fill="white" />
    </svg>
);

const formatHash = (h) => h ? `${h.substring(0, 10)}...${h.substring(h.length - 8)}` : 'N/A';

const formatValue = (v, chain) => {
    const val = parseInt(v);
    if (isNaN(val)) return '0.0000 ' + (chain === 'eth' ? 'ETH' : 'BTC');
    if (chain === 'eth') return (val / 1e18).toFixed(4) + ' ETH';
    return (val / 1e8).toFixed(4) + ' BTC';
};

const timeAgo = (timestamp) => {
    if (!timestamp || isNaN(timestamp)) return 'N/A';
    const seconds = Math.floor((new Date() - new Date(timestamp * 1000)) / 1000);
    if (seconds < 0) return 'Just now';
    if (seconds < 60) return `${seconds}s ago`;
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return `${minutes}m ago`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `${hours}h ago`;
    const days = Math.floor(hours / 24);
    if (days < 30) return `${days}d ago`;
    return new Date(timestamp * 1000).toLocaleDateString();
};

function Sidebar() {
    const location = useLocation();
    const isEth = location.pathname.startsWith('/eth') || location.pathname === '/';
    const isBtc = location.pathname.startsWith('/btc');

    return (
        <div className="sidebar">
            <Link to="/" className="nav-brand">
                <Database size={28} />
                <span>ChainExplorer</span>
            </Link>

            <div className="nav-links">
                <Link to="/" className={`nav-item ${isEth ? 'active' : ''}`}>
                    <EthLogo size={20} />
                    Ethereum
                </Link>
                <Link to="/btc" className={`nav-item ${isBtc ? 'active-btc' : ''}`}>
                    <BtcLogo size={20} />
                    Bitcoin
                </Link>

                <div style={{ marginTop: '32px', paddingLeft: '16px', fontSize: '0.8rem', color: 'var(--text-dim)', textTransform: 'uppercase', letterSpacing: '0.1em' }}>
                    Network Status
                </div>
                <div className={`nav-item active`} style={{ marginTop: '8px', opacity: 0.8, background: 'transparent', boxShadow: 'none' }}>
                    <div className="badge badge-success" style={{ width: '8px', height: '8px', padding: 0, borderRadius: '50%', marginRight: '8px' }}></div>
                    <span style={{ color: 'var(--success)', fontSize: '0.9rem' }}>Live Indexing</span>
                </div>
            </div>
        </div>
    );
}

function SearchHeader() {
    const [query, setQuery] = useState('');
    const navigate = useNavigate();

    const handleSearch = (e) => {
        e.preventDefault();
        let q = query.trim();
        if (!q) return;

        // Smart detection
        if (q.startsWith('0x') || q.startsWith('0X')) {
            const cleanQ = q.substring(2);
            if (cleanQ.length === 64) navigate(`/eth/tx/${q}`);
            else if (cleanQ.length === 40) navigate(`/eth/address/${q}`);
            else if (!isNaN(parseInt(q, 16))) navigate(`/eth/block/${parseInt(q, 16)}`);
            else navigate(`/eth/tx/${q}`); // fallback
        } else if (q.length === 64) {
            // Priority: if it's strictly hex, it could be either. 
            // But usually BTC txs are searched without 0x.
            navigate(`/btc/tx/${q}`);
        } else if (!isNaN(q) && q.length < 10) {
            // Likely a block number
            navigate(`/eth/block/${q}`);
        } else if (q.length >= 26 && q.length <= 62) {
            // BTC addresses are typically 26-62 characters
            navigate(`/btc/address/${q}`);
        } else {
            // Try ETH tx as default if it's 64 chars hex (even without 0x)
            if (/^[0-9a-fA-F]{64}$/.test(q)) {
                navigate(`/eth/tx/0x${q}`);
            } else {
                alert("Unrecognized format. Tip: ETH hashes start with 0x.");
            }
        }
    };

    return (
        <div className="content-header">
            <form className="search-box" onSubmit={handleSearch}>
                <Search className="search-icon" size={20} />
                <input
                    type="text"
                    placeholder="Search Address / Tx / Block..."
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                />
            </form>
            <div style={{ display: 'flex', gap: '12px' }}>
                <div className="glass" style={{ padding: '8px 16px', display: 'flex', alignItems: 'center', gap: '8px' }}>
                    <Clock size={16} color="var(--text-dim)" />
                    <span style={{ fontSize: '0.85rem' }}>{new Date().toLocaleTimeString()}</span>
                </div>
            </div>
        </div>
    );
}

function Dashboard({ chain }) {
    const [blocks, setBlocks] = useState([]);
    const [txs, setTxs] = useState([]);
    const [loading, setLoading] = useState(true);
    const [activeTab, setActiveTab] = useState('blocks'); // 'blocks' or 'txs'

    useEffect(() => {
        const fetchData = async () => {
            try {
                const [bRes, tRes] = await Promise.all([
                    api.get(`/${chain}/blocks/latest`),
                    api.get(`/${chain}/transactions/latest`)
                ]);

                setBlocks(bRes.data || []);
                setTxs(tRes.data || []);
                setLoading(false);
            } catch (err) {
                console.error("Fetch error:", err);
            }
        };

        fetchData();
        const interval = setInterval(fetchData, 3000);
        return () => clearInterval(interval);
    }, [chain]);

    if (loading && blocks.length === 0) return <div className="animate-fade">Loading Dashboard...</div>;

    const accentColor = chain === 'eth' ? 'var(--accent-eth)' : 'var(--accent-btc)';

    return (
        <div className="animate-fade">
            <div style={{ display: 'flex', alignItems: 'center', gap: '16px', marginBottom: '32px' }}>
                <h1 style={{ margin: 0, fontSize: '2.4rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '16px' }}>
                    {chain === 'eth' ? <EthLogo size={40} /> : <BtcLogo size={40} />}
                    {chain === 'eth' ? 'Ethereum' : 'Bitcoin'}
                </h1>
                <div className={`badge ${chain === 'eth' ? 'badge-eth' : 'badge-btc'}`} style={{ padding: '6px 12px', fontSize: '0.9rem' }}>
                    Mainnet
                </div>
            </div>

            <div style={{ display: 'flex', gap: '12px', marginBottom: '24px' }}>
                <button
                    className={`tab-btn ${activeTab === 'blocks' ? 'active' : ''}`}
                    onClick={() => setActiveTab('blocks')}
                    style={{
                        borderBottom: activeTab === 'blocks' ? `2px solid ${accentColor}` : 'none',
                        color: activeTab === 'blocks' ? 'var(--text)' : 'var(--text-dim)'
                    }}
                >
                    Recent Blocks
                </button>
                <button
                    className={`tab-btn ${activeTab === 'txs' ? 'active' : ''}`}
                    onClick={() => setActiveTab('txs')}
                    style={{
                        borderBottom: activeTab === 'txs' ? `2px solid var(--success)` : 'none',
                        color: activeTab === 'txs' ? 'var(--text)' : 'var(--text-dim)'
                    }}
                >
                    Latest Transactions
                </button>
            </div>

            <div className="tab-content animate-fade">
                {activeTab === 'blocks' ? (
                    <div className="glass data-card" style={{ borderLeft: `4px solid ${accentColor}` }}>
                        <div className="card-header">
                            <span className="card-title" style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                                {chain === 'eth' ? <EthLogo size={20} /> : <BtcLogo size={20} />}
                                Recent Blocks
                            </span>
                            <Activity size={20} color={accentColor} />
                        </div>
                        <div className="table-container">
                            <table>
                                <thead>
                                    <tr>
                                        <th>Height</th>
                                        <th>Time</th>
                                        <th>{chain === 'eth' ? 'Miner' : 'Tx Count'}</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {blocks.map(b => (
                                        <tr key={b.number || b.height} className="animate-fade">
                                            <td>
                                                <Link to={`/${chain}/block/${b.number || b.height}`} className={`hash ${chain === 'btc' ? 'hash-btc' : ''}`}>
                                                    #{b.number || b.height}
                                                </Link>
                                            </td>
                                            <td style={{ color: 'var(--text-dim)', fontSize: '0.85rem' }}>
                                                {timeAgo(b.timestamp)}
                                            </td>
                                            <td style={{ fontSize: '0.85rem' }}>
                                                {chain === 'eth' ? formatHash(b.miner) : `Tx: ${b.tx_count || 0}`}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </div>
                ) : (
                    <div className="glass data-card" style={{ borderLeft: `4px solid var(--success)` }}>
                        <div className="card-header">
                            <span className="card-title" style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                                {chain === 'eth' ? <EthLogo size={20} /> : <BtcLogo size={20} />}
                                Latest Transactions
                            </span>
                            <Activity size={20} color="var(--success)" />
                        </div>
                        <div className="table-container">
                            <table>
                                <thead>
                                    <tr>
                                        <th>Hash</th>
                                        <th>Value</th>
                                        <th>Time</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {txs.map(tx => (
                                        <tr key={tx.tx_hash || tx.txid}>
                                            <td className="hash" style={{ fontSize: '0.85rem' }}>
                                                <Link to={`/${chain}/tx/${tx.tx_hash || tx.txid}`} className={`hash ${chain === 'btc' ? 'hash-btc' : ''}`}>
                                                    {formatHash(tx.tx_hash || tx.txid)}
                                                </Link>
                                            </td>
                                            <td>
                                                <span className="badge badge-success">
                                                    {formatValue(tx.value || tx.total_value, chain)}
                                                </span>
                                            </td>
                                            <td style={{ color: 'var(--text-dim)', fontSize: '0.85rem' }}>
                                                {timeAgo(tx.timestamp)}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </div>
                )}
            </div>
        </div>
    );
}

function DetailView({ type, chain }) {
    const { id, address } = useParams();
    const identifier = id || address;
    const [data, setData] = useState(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        setLoading(true);
        setError(null);
        api.get(`/${chain}/${type}/${identifier}`)
            .then(res => setData(res.data))
            .catch(err => {
                console.error(err);
                setError("Could not find the requested data.");
            })
            .finally(() => setLoading(false));
    }, [identifier, type, chain]);

    if (loading) return <div className="animate-fade">Fetching details...</div>;
    if (error) return (
        <div className="glass data-card" style={{ textAlign: 'center', padding: '40px' }}>
            <AlertCircle size={48} color="var(--danger)" style={{ marginBottom: '16px' }} />
            <h3>{error}</h3>
            <p style={{ color: 'var(--text-dim)' }}>The hash <b>{identifier}</b> might not be indexed yet or is invalid.</p>
            <Link to="/" className="nav-item active" style={{ display: 'inline-flex', marginTop: '20px' }}>Back to Home</Link>
        </div>
    );

    const renderFieldValue = (key, val) => {
        if (key.toLowerCase().includes('hash') || key === 'tx_hash' || key === 'txid' || key === 'miner') {
            return <span className="hash" style={{ fontSize: '0.9rem' }}>{val}</span>;
        }
        if (key.toLowerCase().includes('timestamp')) {
            return <div style={{ display: 'flex', gap: '8px', alignItems: 'center' }}>
                <span>{new Date(val * 1000).toLocaleString()}</span>
                <span className="badge glass" style={{ color: 'var(--text-dim)' }}>{timeAgo(val)}</span>
            </div>;
        }
        if (key === 'value' || key === 'total_value' || key === 'balance' || key === 'total_received' || key === 'total_sent') {
            return <span className="badge badge-success" style={{ fontSize: '0.9rem' }}>{formatValue(val, chain)}</span>;
        }
        return val.toString();
    };

    return (
        <div className="animate-fade">
            <div style={{ marginBottom: '32px', display: 'flex', alignItems: 'center', gap: '12px' }}>
                <Link to="/" style={{ color: 'var(--text-dim)', textDecoration: 'none', fontSize: '0.9rem' }}>Explorer</Link>
                <ChevronRight size={14} color="var(--text-dim)" />
                <span style={{ fontWeight: 600, fontSize: '0.9rem' }}>{type.toUpperCase()}</span>
            </div>

            <h2 style={{ marginBottom: '24px', fontSize: '1.8rem' }}>
                {type === 'address' ? 'Wallet Details' : type.toUpperCase() + ' Details'}
            </h2>

            <div className="glass data-card" style={{ padding: '8px 24px' }}>
                <div className="detail-grid">
                    {Object.entries(data).map(([key, val]) => {
                        if (typeof val === 'object' && val !== null) return null;
                        return (
                            <div className="detail-item" key={key}>
                                <div className="detail-label">{key.replace('_', ' ').toUpperCase()}</div>
                                <div className="detail-value">{renderFieldValue(key, val)}</div>
                            </div>
                        );
                    })}
                </div>
            </div>

            {data.recent_transactions && data.recent_transactions.length > 0 && (
                <div style={{ marginTop: '48px' }}>
                    <h3 style={{ marginBottom: '20px' }}>Related Transactions</h3>
                    <div className="glass table-container">
                        <table>
                            <thead>
                                <tr>
                                    <th>Hash</th>
                                    <th>Block</th>
                                    <th>Value</th>
                                    <th>Time</th>
                                </tr>
                            </thead>
                            <tbody>
                                {data.recent_transactions.map(tx => (
                                    <tr key={tx.tx_hash || tx.txid}>
                                        <td className="hash">
                                            <Link to={`/${chain}/tx/${tx.tx_hash || tx.txid}`} className={`hash ${chain === 'btc' ? 'hash-btc' : ''}`}>
                                                {formatHash(tx.tx_hash || tx.txid)}
                                            </Link>
                                        </td>
                                        <td>#{tx.block_number || tx.block_height}</td>
                                        <td>{formatValue(tx.value || tx.total_value, chain)}</td>
                                        <td style={{ color: 'var(--text-dim)' }}>{timeAgo(tx.timestamp)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </div>
            )}
        </div>
    );
}

function App() {
    return (
        <Router>
            <div className="app-container">
                <Sidebar />
                <div className="main-content">
                    <SearchHeader />
                    <Routes>
                        <Route path="/" element={<Dashboard chain="eth" />} />
                        <Route path="/btc" element={<Dashboard chain="btc" />} />

                        <Route path="/eth/address/:address" element={<DetailView type="address" chain="eth" />} />
                        <Route path="/eth/block/:id" element={<DetailView type="block" chain="eth" />} />
                        <Route path="/eth/tx/:id" element={<DetailView type="tx" chain="eth" />} />

                        <Route path="/btc/address/:address" element={<DetailView type="address" chain="btc" />} />
                        <Route path="/btc/block/:id" element={<DetailView type="block" chain="btc" />} />
                        <Route path="/btc/tx/:id" element={<DetailView type="tx" chain="btc" />} />
                    </Routes>
                </div>
            </div>
        </Router>
    );
}

export default App;
